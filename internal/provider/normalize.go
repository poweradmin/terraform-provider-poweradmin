// Copyright Poweradmin Development Team 2025, 2026
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/types"
	"golang.org/x/net/idna"
	"golang.org/x/text/unicode/norm"
)

// Helpers that keep state matching the plan without masking real drift:
// preserving configured spellings the API normalizes (case, zone suffixes,
// trailing dots, TXT quotes) and mapping empty API responses back to the
// configured null/empty form. Used by the zone, record, rrset, and template resources.

// normalizeTypeCase preserves the configured type spelling when the API
// returns the same type in different case (the server uppercases types).
func normalizeTypeCase(configured, fromAPI string) string {
	if strings.EqualFold(configured, fromAPI) {
		return configured
	}
	return fromAPI
}

// normalizeEmptyString maps an empty API response to the configured value's
// own empty form: "" stays "", null stays null, and a dropped non-empty
// configured value becomes null so the discrepancy surfaces.
func normalizeEmptyString(configured types.String, fromAPI string) types.String {
	if fromAPI != "" {
		return types.StringValue(fromAPI)
	}
	if !configured.IsNull() && !configured.IsUnknown() && configured.ValueString() == "" {
		return configured
	}
	return types.StringNull()
}

// normalizeTXTQuotes preserves the configured TXT content when the API returns
// it wrapped in the quotes that the server's txt_auto_quote setting adds.
func normalizeTXTQuotes(configured, fromAPI, recordType string) string {
	if strings.EqualFold(recordType, "TXT") && configured != "" && fromAPI == `"`+configured+`"` {
		return configured
	}
	return fromAPI
}

// normalizeRecordContent preserves the configured content value when the API
// strips trailing dots from FQDN content, or returns a hostname target in
// another spelling (case, Unicode vs punycode) for the hostname-target types.
func normalizeRecordContent(configured, fromAPI, recordType string) string {
	if recordContentEqual(configured, fromAPI, recordType) {
		return configured
	}
	return fromAPI
}

// preferenceInContentEqual reports whether a configured bare host with its
// preference in priority is the "<pref> <host>" content, priority 0, that
// Poweradmin 4.6.0+ (and 4.x patch releases) returns for AFSDB, KX and NID.
func preferenceInContentEqual(configured string, configuredPrio int64, fromAPI string, apiPrio int64, recordType string) bool {
	t := strings.ToUpper(recordType)
	switch t {
	case "AFSDB", "KX", "NID":
	default:
		return false
	}
	// The server fills in its default when no preference is given; NID keeps 0
	if configuredPrio < 1 && t == "KX" {
		configuredPrio = 10
	} else if configuredPrio < 1 && t == "AFSDB" {
		configuredPrio = 1
	}
	if apiPrio != 0 || len(strings.Fields(configured)) != 1 {
		return false
	}
	return recordContentEqual(strconv.FormatInt(configuredPrio, 10)+" "+strings.TrimSpace(configured), fromAPI, recordType)
}

// recordContentEqual reports whether configured content is the same value the
// API returned. Hostname fields are compared canonically for the types and
// fields the server converts to punycode (DnsIdnService::convertContentToPunycode);
// other fields and other types (CAA, ...) must match up to a trailing dot, and
// TXT also matches with the quotes the server strips from single-string content.
func recordContentEqual(configured, fromAPI, recordType string) bool {
	if configured == "" {
		return false
	}
	if configured == fromAPI || strings.TrimSuffix(configured, ".") == fromAPI {
		return true
	}
	t := strings.ToUpper(recordType)
	if t == "TXT" {
		return unquoteTXT(configured) == fromAPI
	}
	switch t {
	case "CNAME", "NS", "PTR", "DNAME", "ALIAS", "MR":
		return dnsNamesEqual(configured, fromAPI)
	case "NID":
		return nidContentEqual(configured, fromAPI)
	case "MX", "KX", "AFSDB", "SRV", "NAPTR", "RP", "MINFO", "HTTPS", "SVCB", "LP":
	default:
		return false
	}
	c, a := strings.Fields(configured), strings.Fields(fromAPI)
	if len(c) == 0 || len(c) != len(a) {
		return false
	}
	for i := range c {
		if isHostnameField(t, i, len(c)) {
			if !dnsNamesEqual(c[i], a[i]) {
				return false
			}
		} else if c[i] != a[i] && ((t != "HTTPS" && t != "SVCB") || quoteEch(c[i]) != a[i]) {
			return false
		}
	}
	return true
}

// nidContentEqual compares NID "<pref> <node id>" content with the node id in
// the server's form (NIDRecordValidator): four colon groups, each zero-padded.
func nidContentEqual(configured, fromAPI string) bool {
	c, a := strings.Fields(configured), strings.Fields(fromAPI)
	switch {
	case len(c) == 2 && len(a) == 2 && c[0] == a[0]:
		return strings.EqualFold(canonicalNodeID(c[1]), canonicalNodeID(a[1]))
	case len(c) == 1 && len(a) == 1:
		// Older servers return the bare node id with the preference in priority
		return strings.EqualFold(canonicalNodeID(c[0]), canonicalNodeID(a[0]))
	}
	return false
}

var nodeIDGroups = regexp.MustCompile(`^[0-9a-fA-F]{1,4}(:[0-9a-fA-F]{1,4}){3}$`)
var nodeIDBare = regexp.MustCompile(`^[0-9a-fA-F]{16}$`)

// canonicalNodeID pads a well-formed node id to the server's form; anything
// else is returned unchanged so malformed values still compare as drift.
func canonicalNodeID(id string) string {
	var groups []string
	switch {
	case nodeIDGroups.MatchString(id):
		groups = strings.Split(id, ":")
	case nodeIDBare.MatchString(id):
		groups = []string{id[0:4], id[4:8], id[8:12], id[12:16]}
	default:
		return id
	}
	for i, g := range groups {
		groups[i] = strings.Repeat("0", 4-len(g)) + g
	}
	return strings.Join(groups, ":")
}

// unquoteTXT trims TXT content and strips the quotes around a single string, the
// way API v2 stores and returns it (RecordResource::stripTxtQuotes).
func unquoteTXT(content string) string {
	c := strings.TrimSpace(content)
	if len(c) > 1 && strings.HasPrefix(c, `"`) && strings.HasSuffix(c, `"`) && !strings.Contains(c, `" "`) {
		return c[1 : len(c)-1]
	}
	return c
}

var unquotedEch = regexp.MustCompile(`(?i)^(ech)=([^"\s]+)$`)

// quoteEch quotes an unquoted ech SvcParam the way the server stores it
// (DnsFormatter::quoteEch): ech=X becomes ech="X".
func quoteEch(field string) string {
	return unquotedEch.ReplaceAllString(field, `$1="$2"`)
}

// isHostnameField reports whether field i of n holds a hostname: the last
// field (MX, KX, AFSDB with or without a leading priority, SRV, NAPTR), the
// second (HTTPS, SVCB, LP target) or every field (RP, MINFO).
func isHostnameField(recordType string, i, n int) bool {
	switch recordType {
	case "RP", "MINFO":
		return true
	case "HTTPS", "SVCB", "LP":
		return i == 1
	}
	return i == n-1
}

// dnsNameProfile applies UTS 46 mapping (NFC, case folding, fullwidth and
// ligature mapping) like the server's idn_to_ascii, without STD3 or label
// validation so "_" and "*" labels pass through.
var dnsNameProfile = idna.New(idna.MapForLookup(), idna.Transitional(false), idna.StrictDomainName(false), idna.ValidateLabels(false))

// canonicalDNSName returns the comparison form of a DNS name: UTS 46 mapped,
// punycode, lowercase, no trailing dot. Unconvertible input is compared NFC
// lowercased as-is.
func canonicalDNSName(name string) string {
	name = strings.TrimSuffix(name, ".")
	if ascii, err := dnsNameProfile.ToASCII(name); err == nil {
		return strings.ToLower(ascii)
	}
	return strings.ToLower(norm.NFC.String(name))
}

// dnsNamesEqual reports whether two names are the same DNS name, ignoring
// case, a trailing dot and Unicode vs punycode spelling.
func dnsNamesEqual(a, b string) bool {
	return canonicalDNSName(a) == canonicalDNSName(b)
}

// normalizeZoneName preserves the configured zone name when the API returns
// the same name in its stored form (punycode, lowercase, no trailing dot).
func normalizeZoneName(configured, fromAPI string) string {
	if configured != "" && dnsNamesEqual(configured, fromAPI) {
		return configured
	}
	return fromAPI
}

// normalizeRecordName preserves the configured name when it is the FQDN form
// of the relative name the API returned (zone suffix stripped, "@" for apex),
// or the same name in another spelling (case, trailing dot, Unicode vs punycode).
func normalizeRecordName(configured, fromAPI, zoneName string) string {
	if configured == fromAPI {
		return configured
	}
	zoneName = strings.TrimSuffix(zoneName, ".")
	if zoneName == "" {
		// Zone name unknown (lookup failed): trust the configured name the
		// caller just sent; Read fails before reaching this fallback.
		if configured != "" {
			return configured
		}
		return fromAPI
	}
	if configured == "" {
		return fromAPI
	}
	if fromAPI == "@" {
		if configured == "@" || dnsNamesEqual(configured, zoneName) {
			return configured
		}
		return fromAPI
	}
	if dnsNamesEqual(configured, fromAPI) || dnsNamesEqual(configured, fromAPI+"."+zoneName) {
		return configured
	}
	return fromAPI
}
