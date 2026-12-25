# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.10.0](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.9.1...v0.10.0) (2026-12-25)


### Features

* **dnssec:** import an existing private key into poweradmin_dnssec_key ([#120](https://github.com/poweradmin/terraform-provider-poweradmin/issues/120)) ([c6b5bb3](https://github.com/poweradmin/terraform-provider-poweradmin/commit/c6b5bb371c70509250c3e3b3ec7fd903b16cbace))


### Bug Fixes

* **deps:** update Go and x/net for security fixes ([#132](https://github.com/poweradmin/terraform-provider-poweradmin/issues/132)) ([977b57a](https://github.com/poweradmin/terraform-provider-poweradmin/commit/977b57af7c6c781884aa86e34ac47dba8c878855))
* **records:** compare a NID node id in the zero-padded form the server stores ([8dec38c](https://github.com/poweradmin/terraform-provider-poweradmin/commit/8dec38c16f9c6c9dd413173ae6e6daafdd812569))
* **records:** fold a KX or AFSDB host set without a priority with the server's default preference ([69e8466](https://github.com/poweradmin/terraform-provider-poweradmin/commit/69e84665e275cb0eeae924426a4a9ccc2b59c2ba))
* **records:** keep a KX, AFSDB or NID preference set in priority stable when the server returns it in the content ([bbd365a](https://github.com/poweradmin/terraform-provider-poweradmin/commit/bbd365aa7d9398df2d912506fb59c326a3143a2d))
* **records:** keep quoted single-string TXT content stable after apply ([#126](https://github.com/poweradmin/terraform-provider-poweradmin/issues/126)) ([6984697](https://github.com/poweradmin/terraform-provider-poweradmin/commit/69846979f26cb8b6d7e10e4b4c54876c00516d57))
* **records:** pad only a well-formed NID node id and compare the bare form older servers return ([c26c5cc](https://github.com/poweradmin/terraform-provider-poweradmin/commit/c26c5cc50128c25931cdce0e5f53645465d47600))


### Documentation

* note the operations a scoped API key needs ([#124](https://github.com/poweradmin/terraform-provider-poweradmin/issues/124)) ([b37e0ea](https://github.com/poweradmin/terraform-provider-poweradmin/commit/b37e0ea69d8d0f240893625fd3941466a710fa9c))

## [0.9.1](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.9.0...v0.9.1) (2026-11-21)


### Documentation

* add DNSSEC, zone metadata and zone template guides ([#119](https://github.com/poweradmin/terraform-provider-poweradmin/issues/119)) ([fb4ebbb](https://github.com/poweradmin/terraform-provider-poweradmin/commit/fb4ebbbaa10731230156b3df7a6dd633019d9003))
* bring the README compatibility and resource tables up to 0.9.0 ([#117](https://github.com/poweradmin/terraform-provider-poweradmin/issues/117)) ([fe12fe1](https://github.com/poweradmin/terraform-provider-poweradmin/commit/fe12fe190446ef40fb80a692b88e3aa0221f14a6))

## [0.9.0](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.8.1...v0.9.0) (2026-11-20)


### Features

* **metadata:** add poweradmin_zone_metadata resource and data sources ([#101](https://github.com/poweradmin/terraform-provider-poweradmin/issues/101)) ([1f2efed](https://github.com/poweradmin/terraform-provider-poweradmin/commit/1f2efed85b4d551c1a68499ea7334924431af718))
* **zone-template:** add an optional groups attribute to share a template with user groups ([2bf308a](https://github.com/poweradmin/terraform-provider-poweradmin/commit/2bf308ad22461be3b2f5e21a33a8e7e193454a33))


### Bug Fixes

* plan a new id when zone_id is remapped to the same zone ([#109](https://github.com/poweradmin/terraform-provider-poweradmin/issues/109)) ([b5ce2a8](https://github.com/poweradmin/terraform-provider-poweradmin/commit/b5ce2a863d7ed1ff7cbca80ef382a044c5a1894c))
* **zone-metadata:** keep API-RECTIFY and NSEC3NARROW at 0 on the PowerDNS API backend and validate the kind charset ([#108](https://github.com/poweradmin/terraform-provider-poweradmin/issues/108)) ([86a1c74](https://github.com/poweradmin/terraform-provider-poweradmin/commit/86a1c741a6e85787504281b6d714daee4c8de302))
* **zone-template:** plan an unknown owner when is_global changes ([a1061b3](https://github.com/poweradmin/terraform-provider-poweradmin/commit/a1061b3cec78d08a0a5cba964c549a8eb5b4a72d))
* **zone:** do not promise the prior masters when a zone leaves SLAVE ([#105](https://github.com/poweradmin/terraform-provider-poweradmin/issues/105)) ([f0e88ba](https://github.com/poweradmin/terraform-provider-poweradmin/commit/f0e88baf2513aee4babe4ee437681a5151091d97))
* **zone:** keep a stored description when the config leaves it out ([#116](https://github.com/poweradmin/terraform-provider-poweradmin/issues/116)) ([b274f8d](https://github.com/poweradmin/terraform-provider-poweradmin/commit/b274f8ddf3139749872ea7d396bc711b28398c57))
* **zone:** refuse an account change on an existing zone instead of sending it to an API that ignores it ([#103](https://github.com/poweradmin/terraform-provider-poweradmin/issues/103)) ([742d154](https://github.com/poweradmin/terraform-provider-poweradmin/commit/742d154b1b4d7c874497c50dffcd6a5699eafe61))
* **zone:** send masters on update only when it is configured ([#104](https://github.com/poweradmin/terraform-provider-poweradmin/issues/104)) ([53f3100](https://github.com/poweradmin/terraform-provider-poweradmin/commit/53f3100e2286f28d0c56ffc79bdf7737b0e5bdf5))


### Dependency Updates

* bump go to 1.27.4 and golang.org/x dependencies ([#115](https://github.com/poweradmin/terraform-provider-poweradmin/issues/115)) ([49c0338](https://github.com/poweradmin/terraform-provider-poweradmin/commit/49c03380d7197156314b69765ab8bd0b82cf0b58))


### Documentation

* **zone-metadata:** list every kind Poweradmin refuses as read-only before 4.5.0 ([#110](https://github.com/poweradmin/terraform-provider-poweradmin/issues/110)) ([587a084](https://github.com/poweradmin/terraform-provider-poweradmin/commit/587a084182ac59e3b52503023f7c1c68a7f758b7))
* **zone:** note the account characters and naming rule Poweradmin 4.6.0 enforces on create ([#114](https://github.com/poweradmin/terraform-provider-poweradmin/issues/114)) ([78a0611](https://github.com/poweradmin/terraform-provider-poweradmin/commit/78a0611ac33d0c9cbf5da9a27b6dd248701bacaf))
* **zone:** say a SLAVE zone's masters cannot be cleared ([#106](https://github.com/poweradmin/terraform-provider-poweradmin/issues/106)) ([3814a51](https://github.com/poweradmin/terraform-provider-poweradmin/commit/3814a51da574da0b2c44cdc8be4718c8b710be2e))

## [0.8.1](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.8.0...v0.8.1) (2026-10-31)


### Dependency Updates

* **tools:** bump copywrite to v0.25.3 ([#96](https://github.com/poweradmin/terraform-provider-poweradmin/issues/96)) ([39bb50c](https://github.com/poweradmin/terraform-provider-poweradmin/commit/39bb50cce2c611fe4a0be0dcebf1ce51c5253057))
* **tools:** bump the tools module Go directive to 1.27.3 ([#98](https://github.com/poweradmin/terraform-provider-poweradmin/issues/98)) ([f79677a](https://github.com/poweradmin/terraform-provider-poweradmin/commit/f79677a29ef2c02f77d742c36872ca217e36478b))

## [0.8.0](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.7.0...v0.8.0) (2026-10-31)


### Features

* **record:** add an optional comment attribute to poweradmin_record and the records data source ([#88](https://github.com/poweradmin/terraform-provider-poweradmin/issues/88)) ([6f8cb8d](https://github.com/poweradmin/terraform-provider-poweradmin/commit/6f8cb8dc4a92619bbc12440307637104fc109da2))


### Bug Fixes

* **records:** compare IDN hostname targets and zone lookups by their punycode form ([#94](https://github.com/poweradmin/terraform-provider-poweradmin/issues/94)) ([e6807ed](https://github.com/poweradmin/terraform-provider-poweradmin/commit/e6807ed5312cb328b8fcfa26c31e8f098e498ee3))
* **zones:** keep configured zone and record names that the server stores as punycode ([#92](https://github.com/poweradmin/terraform-provider-poweradmin/issues/92)) ([a1d0f40](https://github.com/poweradmin/terraform-provider-poweradmin/commit/a1d0f4068d107d295773df70b80c94bf15e9377e))


### Dependency Updates

* bump golang.org/x/net to v0.62.0 and Go to 1.27.3 ([#95](https://github.com/poweradmin/terraform-provider-poweradmin/issues/95)) ([7a1b4ba](https://github.com/poweradmin/terraform-provider-poweradmin/commit/7a1b4ba0e4bdeec651f92a30189b7bfb14c9ccf9))

## [0.7.0](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.6.3...v0.7.0) (2026-10-20)


### Features

* **dnssec:** add poweradmin_dnssec_key resource for the Poweradmin 4.5.0 DNSSEC key API ([9e946d3](https://github.com/poweradmin/terraform-provider-poweradmin/commit/9e946d354676f338280955ffda381e47bc3ac52c))
* **dnssec:** add poweradmin_dnssec_keys data source ([daa85e8](https://github.com/poweradmin/terraform-provider-poweradmin/commit/daa85e8df8d34a52898d1e8c9931e2745e216782))
* **dnssec:** add poweradmin_zone_dnssec resource and data source to sign zones and read their status ([940e6d5](https://github.com/poweradmin/terraform-provider-poweradmin/commit/940e6d5159373a27b635eecff097cf00db395d0e))
* support soa_edit_api on zone creation ([#69](https://github.com/poweradmin/terraform-provider-poweradmin/issues/69)) ([c1e0549](https://github.com/poweradmin/terraform-provider-poweradmin/commit/c1e054983254f494ce1230395742b6fcc2efd67a))


### Bug Fixes

* add force_destroy so a group owning zones can still be deleted ([#71](https://github.com/poweradmin/terraform-provider-poweradmin/issues/71)) ([dc9b57f](https://github.com/poweradmin/terraform-provider-poweradmin/commit/dc9b57f38ab266f04e9e8e48e5c51b76d6cddd58))
* **deps:** update Go to 1.26.10 and golang.org/x/net to 0.61.0 ([#87](https://github.com/poweradmin/terraform-provider-poweradmin/issues/87)) ([2659bd7](https://github.com/poweradmin/terraform-provider-poweradmin/commit/2659bd7fc9031a675685ab0ba1b0dd0b46be9b0f))
* **dnssec:** keep an imported KSK in place when PowerDNS reports it as csk and stop pinning ds across plans ([1283970](https://github.com/poweradmin/terraform-provider-poweradmin/commit/1283970fdc5ab6bbdc7df954e9ed909df61207ee))
* **record:** plan a new id when an in-place update changes an encoded api backend record id ([#83](https://github.com/poweradmin/terraform-provider-poweradmin/issues/83)) ([85f33ee](https://github.com/poweradmin/terraform-provider-poweradmin/commit/85f33ee7cf409ceab547a5bb1235c1ef38d44377))
* **templates:** unwrap the template, templates, record and records envelopes of the zone template API ([9ab57cf](https://github.com/poweradmin/terraform-provider-poweradmin/commit/9ab57cfbca42a6fa903058ede4138c2396ad38ab))
* **zones:** read the canonical zone id and keep dependent resources in place when only the id of the same zone changes ([#82](https://github.com/poweradmin/terraform-provider-poweradmin/issues/82)) ([940bd44](https://github.com/poweradmin/terraform-provider-poweradmin/commit/940bd444b6cb42811b29ed724490c3b8555cb7c0))


### Dependency Updates

* bump google.golang.org/grpc to v1.83.1 ([3a0f9cb](https://github.com/poweradmin/terraform-provider-poweradmin/commit/3a0f9cb76755a0945b3019ec6726e2dcacd49f33))
* bump google.golang.org/grpc to v1.83.2 ([442e5ed](https://github.com/poweradmin/terraform-provider-poweradmin/commit/442e5edff89a30b7d52353e12a69dc0bdbccee5a))


### Documentation

* document DNSSEC support and its Poweradmin 4.5.0 requirement ([d87e127](https://github.com/poweradmin/terraform-provider-poweradmin/commit/d87e1271b3da026a0f3cd556012cb87230f294d9))

## [0.6.3](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.6.2...v0.6.3) (2026-08-15)


### Bug Fixes

* bump go to 1.26.6 and grpc to v1.82.1 for govulncheck advisories ([#67](https://github.com/poweradmin/terraform-provider-poweradmin/issues/67)) ([5155d64](https://github.com/poweradmin/terraform-provider-poweradmin/commit/5155d640d493caaf4a87302810598350bfc4579a))


### Dependency Updates

* bump github.com/hashicorp/terraform-plugin-log ([#65](https://github.com/poweradmin/terraform-provider-poweradmin/issues/65)) ([acb7230](https://github.com/poweradmin/terraform-provider-poweradmin/commit/acb72306ec348506ec24f4b92dbd65e14d3eeb13))

## [0.6.2](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.6.1...v0.6.2) (2026-07-23)


### Bug Fixes

* bump golang.org/x/text to 0.39.0 for CVE-2026-56852 ([0bba587](https://github.com/poweradmin/terraform-provider-poweradmin/commit/0bba587684f5f4f80833ef94748b7a89df08eb89))


### Miscellaneous

* **deps:** bump the github-actions group with 2 updates ([#62](https://github.com/poweradmin/terraform-provider-poweradmin/issues/62)) ([eaa0869](https://github.com/poweradmin/terraform-provider-poweradmin/commit/eaa0869095695799da03130fc9b88c19d7e34ea9))
* **deps:** bump the github-actions group with 4 updates ([#60](https://github.com/poweradmin/terraform-provider-poweradmin/issues/60)) ([a9b46c0](https://github.com/poweradmin/terraform-provider-poweradmin/commit/a9b46c011c1778ed3ee59244f093bbf0da50a57f))


### Documentation

* extend compatibility table to Poweradmin 4.4.x ([7a8248b](https://github.com/poweradmin/terraform-provider-poweradmin/commit/7a8248bfc4ee02ae4dff7fb54ba9a38fa27f47dc))

## [0.6.1](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.6.0...v0.6.1) (2026-07-10)


### Documentation

* add 0.6.0 compatibility row ([be5976d](https://github.com/poweradmin/terraform-provider-poweradmin/commit/be5976dfee42d572dbf7ef3cbc6dc55f34dd5073))

## [0.6.0](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.5.5...v0.6.0) (2026-07-10)


### ⚠ BREAKING CHANGES

* decode record IDs as numbers or strings so PowerDNS-API-backend deployments work
* reject masters on non-SLAVE zones and align zone create state mapping with read
* changing zone template now forces replacement instead of a silent no-op

### Bug Fixes

* allow clearing user description and stop perm_templ drift when unset ([df8148c](https://github.com/poweradmin/terraform-provider-poweradmin/commit/df8148c22895b2281b90d88ea425751eb8e90ea2))
* bump Go to 1.26.5 for crypto/tls fix (GO-2026-5856) ([329b10f](https://github.com/poweradmin/terraform-provider-poweradmin/commit/329b10f5ff7842c12628404c2ae146e1aec2e863))
* cap API response body reads at 1MiB ([0c5b333](https://github.com/poweradmin/terraform-provider-poweradmin/commit/0c5b333be6022c15398c8236605698004797c634))
* changing zone template now forces replacement instead of a silent no-op ([f64c4cd](https://github.com/poweradmin/terraform-provider-poweradmin/commit/f64c4cdd66023e8602592c546765770857c279ab))
* decode record IDs as numbers or strings so PowerDNS-API-backend deployments work ([dff0b61](https://github.com/poweradmin/terraform-provider-poweradmin/commit/dff0b61b149ea71044d7f22695defa5abf755108))
* detect 404 responses via typed API error instead of substring matching ([5bd1567](https://github.com/poweradmin/terraform-provider-poweradmin/commit/5bd15678235eb817bedf34c51845532e142c87f7))
* escape API URL parameters, reject malformed import IDs and ambiguous lookups, drop dead bulk client ([f075e41](https://github.com/poweradmin/terraform-provider-poweradmin/commit/f075e414d3e53a542e71beb3c1ea2e56812c22d2))
* normalize record names in all CRUD paths instead of rejecting dotted names ([1eb06d8](https://github.com/poweradmin/terraform-provider-poweradmin/commit/1eb06d8fd22a20a163485a41aceef26baefdb14d))
* preserve configured trailing dots in rrset record content ([1b5f62f](https://github.com/poweradmin/terraform-provider-poweradmin/commit/1b5f62f90867abdf49b3d95c42d49470831ef900))
* preserve configured type case for zones, records, and template records ([2ef71af](https://github.com/poweradmin/terraform-provider-poweradmin/commit/2ef71af55d4bc5302bb24e5d72ec2c5ce2dd625b))
* preserve unquoted TXT content in zone template records when txt_auto_quote is enabled ([918857e](https://github.com/poweradmin/terraform-provider-poweradmin/commit/918857ee459144778451a562037bc10a296d948b))
* refuse HTTP redirects so writes are not silently rewritten into GETs ([dbb95ac](https://github.com/poweradmin/terraform-provider-poweradmin/commit/dbb95acab8eecad07ef7a70b44ac4259ad997ff2))
* reject dotted record names with a clear error instead of inconsistent apply ([#51](https://github.com/poweradmin/terraform-provider-poweradmin/issues/51)) ([b783588](https://github.com/poweradmin/terraform-provider-poweradmin/commit/b7835880c7c9eeba7cb0c19ead2aafc7c0fe459b))
* reject masters on non-SLAVE zones and align zone create state mapping with read ([109ecff](https://github.com/poweradmin/terraform-provider-poweradmin/commit/109ecff18ae3473e24f19411a5ad9931d37e1a04))

## [0.5.5](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.5.4...v0.5.5) (2026-07-07)


### Bug Fixes

* enforce TLS 1.2 minimum in insecure mode and clarify insecure attribute docs ([7768d40](https://github.com/poweradmin/terraform-provider-poweradmin/commit/7768d40cad0e9434ba7f787d06df2803e60ec094))


### Miscellaneous

* **deps:** bump actions/checkout in the github-actions group ([#56](https://github.com/poweradmin/terraform-provider-poweradmin/issues/56)) ([603ead5](https://github.com/poweradmin/terraform-provider-poweradmin/commit/603ead53a125333ea25f46a63aef8003916d0ebc))
* **deps:** bump the github-actions group with 2 updates ([#54](https://github.com/poweradmin/terraform-provider-poweradmin/issues/54)) ([a926053](https://github.com/poweradmin/terraform-provider-poweradmin/commit/a926053bcd472a269df2f920233f38a8a2f9ef6f))
* **deps:** bump the github-actions group with 2 updates ([#57](https://github.com/poweradmin/terraform-provider-poweradmin/issues/57)) ([683d307](https://github.com/poweradmin/terraform-provider-poweradmin/commit/683d307f23bcc9580fc51834c99fa5e375d61595))

## [0.5.4](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.5.3...v0.5.4) (2026-06-08)


### Bug Fixes

* bump Go to 1.26.4 to patch stdlib vulnerabilities GO-2026-5037 and GO-2026-5039 ([#52](https://github.com/poweradmin/terraform-provider-poweradmin/issues/52)) ([5d02fdc](https://github.com/poweradmin/terraform-provider-poweradmin/commit/5d02fdca84018df2ca0e94aa78e11ef0d538d14f))

## [0.5.3](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.5.2...v0.5.3) (2026-06-02)


### Miscellaneous

* **deps:** bump go-git to v5.19.1 to fix go-git advisories ([#49](https://github.com/poweradmin/terraform-provider-poweradmin/issues/49)) ([3933725](https://github.com/poweradmin/terraform-provider-poweradmin/commit/39337258388c71a5bcd4780778dc7088a6d0d78b))

## [0.5.2](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.5.1...v0.5.2) (2026-05-31)


### Miscellaneous

* **deps:** enforce 7-day cooldown on Dependabot updates ([d4e364e](https://github.com/poweradmin/terraform-provider-poweradmin/commit/d4e364e15898ed5df51fb35f9b4daa4ff0bdda92))

## [0.5.1](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.5.0...v0.5.1) (2026-05-30)


### Bug Fixes

* detect user 404 via IsNotFoundError instead of exact string match ([#46](https://github.com/poweradmin/terraform-provider-poweradmin/issues/46)) ([b8d5cf4](https://github.com/poweradmin/terraform-provider-poweradmin/commit/b8d5cf40777dc71903483273fa2022db8c85899b))

## [0.5.0](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.9...v0.5.0) (2026-05-27)


### Features

* add poweradmin_zone_template and poweradmin_zone_template_record resources and data sources ([#44](https://github.com/poweradmin/terraform-provider-poweradmin/issues/44)) ([1cd213f](https://github.com/poweradmin/terraform-provider-poweradmin/commit/1cd213fbe4d82d613a4ded60f9da49085bc4fcba))

## [0.4.9](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.8...v0.4.9) (2026-05-27)


### Bug Fixes

* **ci:** inline goreleaser into release-please to publish binaries ([855a68e](https://github.com/poweradmin/terraform-provider-poweradmin/commit/855a68e0e71a6dc7e3e9160a2f6b55fbf901dd1a))

## [0.4.8](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.7...v0.4.8) (2026-05-26)


### Bug Fixes

* **deps:** bump golang.org/x/net in tools to v0.55.0 to address GO-2026-5026 ([#41](https://github.com/poweradmin/terraform-provider-poweradmin/issues/41)) ([00daed9](https://github.com/poweradmin/terraform-provider-poweradmin/commit/00daed96b4e5d24a4a484aaec1b29723767ec98e))


### Miscellaneous

* **deps:** bump golang.org/x/crypto to v0.52.0 ([7776645](https://github.com/poweradmin/terraform-provider-poweradmin/commit/7776645745c4e1c9df65589ec4dbf5fdc3171821))
* **deps:** bump google.golang.org/genproto/googleapis/rpc ([58d9d31](https://github.com/poweradmin/terraform-provider-poweradmin/commit/58d9d31442b149c8e29349210517bc4a9a12c2ef))

## [0.4.7](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.6...v0.4.7) (2026-05-24)


### Bug Fixes

* **deps:** bump golang.org/x/net to v0.55.0 to address GO-2026-5026 ([02eb078](https://github.com/poweradmin/terraform-provider-poweradmin/commit/02eb078b1b33691c81756920910dd98f0184e445))


### Miscellaneous

* **deps:** bump the github-actions group with 5 updates ([#39](https://github.com/poweradmin/terraform-provider-poweradmin/issues/39)) ([3741add](https://github.com/poweradmin/terraform-provider-poweradmin/commit/3741addf768491ed5070058cc0dbd9b2b9de1bbc))

## [0.4.6](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.5...v0.4.6) (2026-05-21)


### Bug Fixes

* **deps:** pin copywrite to v0.25.2 to avoid broken v0.25.3 koanf build ([458c9f7](https://github.com/poweradmin/terraform-provider-poweradmin/commit/458c9f72a29e4bc43aa9d220e26bfcfb6190bd7d))

## [0.4.5](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.4...v0.4.5) (2026-05-20)


### Miscellaneous

* **deps:** bump go module deps and copywrite tool to latest patches ([de06ed5](https://github.com/poweradmin/terraform-provider-poweradmin/commit/de06ed58bad9d656d16f144dbbc98b759b6b5b09))

## [0.4.4](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.3...v0.4.4) (2026-05-16)


### Miscellaneous

* **deps:** bump the github-actions group with 2 updates ([#35](https://github.com/poweradmin/terraform-provider-poweradmin/issues/35)) ([0e4d453](https://github.com/poweradmin/terraform-provider-poweradmin/commit/0e4d453ecb4e3075102e327982085d09368c322d))

## [0.4.3](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.2...v0.4.3) (2026-05-13)


### Bug Fixes

* **tools:** revert copywrite to 0.25.2 (v0.25.3 has koanf type mismatch breaking make generate) ([c51cb4d](https://github.com/poweradmin/terraform-provider-poweradmin/commit/c51cb4d4a011f67b34338dd223e020f146e7a23a))


### Miscellaneous

* add .snyk to ignore false-positive insecure-tls and test fixture findings ([9e9b6db](https://github.com/poweradmin/terraform-provider-poweradmin/commit/9e9b6db86da2b2989dd029d3c59d0df6b89d7445))
* **deps:** bump goldmark to 1.8.2 to address XSS CWE-79 in v1.7.8 ([228af8a](https://github.com/poweradmin/terraform-provider-poweradmin/commit/228af8ae023f28c83bfab047916894d4cce73e30))
* **deps:** bump indirect dependencies and copywrite to 0.25.3 ([4f8e0d8](https://github.com/poweradmin/terraform-provider-poweradmin/commit/4f8e0d8339ef4d212385c0d4d6aeef2fd9e80074))
* **deps:** bump tools indirects to clear x/net infinite loop and go-git CVEs ([896d039](https://github.com/poweradmin/terraform-provider-poweradmin/commit/896d039d8261e5cadd3c4f736b286fc487da5968))
* extend .snyk to ignore unfixable dev-tool transitive findings ([8d24070](https://github.com/poweradmin/terraform-provider-poweradmin/commit/8d24070f44b0f6fca54d0c846265632edbb2b4bc))

## [0.4.2](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.1...v0.4.2) (2026-05-10)


### Bug Fixes

* **ci:** align release-please and GoReleaser for release-please-action v5 ([#32](https://github.com/poweradmin/terraform-provider-poweradmin/issues/32)) ([01536d0](https://github.com/poweradmin/terraform-provider-poweradmin/commit/01536d0aac3de979af594364c7483defd5b84dd3))

## [0.4.1](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.4.0...v0.4.1) (2026-05-10)


### Bug Fixes

* **security:** address GO-2026-4971 and GO-2026-4918 via go 1.26.3 and x/net v0.53.0 ([efae0a5](https://github.com/poweradmin/terraform-provider-poweradmin/commit/efae0a59fbb272bae11a41d2967122cc566d8efa))
* **ci:** build test files in CodeQL to scan all Go sources ([3ff95bf](https://github.com/poweradmin/terraform-provider-poweradmin/commit/3ff95bf5525c33cc333c56326ae30891242e80a0))
* bump Go to 1.26.2 and grpc to v1.79.3 to resolve CVEs ([0a5126d](https://github.com/poweradmin/terraform-provider-poweradmin/commit/0a5126db4a02bbb5f9298da6e5b91630e624812c))


### Miscellaneous

* **deps:** bump actions/setup-go from 6.3.0 to 6.4.0 in the github-actions group ([fe447cd](https://github.com/poweradmin/terraform-provider-poweradmin/commit/fe447cdaab0fdf4f7a52f5ed943cf7019b5aa23b))
* **deps:** bump github.com/hashicorp/terraform-plugin-docs from 0.24.0 to 0.25.0 in /tools ([ab288c3](https://github.com/poweradmin/terraform-provider-poweradmin/commit/ab288c3e652b7136ab6672ec2a70c97f8fdce53d))
* **deps:** bump github.com/hashicorp/terraform-plugin-testing from 1.15.0 to 1.16.0 in the terraform-plugin group ([328bf0c](https://github.com/poweradmin/terraform-provider-poweradmin/commit/328bf0cc76f1e5ca173fdc80736d75f95db039fc))
* **deps:** bump github/codeql-action from 4.35.3 to 4.35.4 in the github-actions group ([71ebe26](https://github.com/poweradmin/terraform-provider-poweradmin/commit/71ebe26e23d91b2e41a2f69486f839a6e71b3887))
* **deps:** bump go to 1.26.3 and golang.org/x/net to v0.53.0 ([62d58c0](https://github.com/poweradmin/terraform-provider-poweradmin/commit/62d58c01f348fa6e72463b69fddcdbfe5ba3c711))
* **deps:** bump googleapis/release-please-action from 4.4.1 to 5.0.0 in the github-actions group ([cca9de4](https://github.com/poweradmin/terraform-provider-poweradmin/commit/cca9de4c9a85f6438874e2fd6e815a106d529e22))
* **deps:** bump the github-actions group with 2 updates ([1199449](https://github.com/poweradmin/terraform-provider-poweradmin/commit/11994492f7215c8a14053b3e720d6b71d5abe6a8))
* **deps:** bump the github-actions group with 2 updates ([c907e79](https://github.com/poweradmin/terraform-provider-poweradmin/commit/c907e79a4321b1ccd84e50a4125f8afbf98746c9))
* **deps:** stagger dependabot schedule across week ([fdbc3ff](https://github.com/poweradmin/terraform-provider-poweradmin/commit/fdbc3fffe0d3525d076b8a160b0684ef39c4f26a))

## [0.4.0](https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.3.0...v0.4.0) (2026-03-25)


### ⚠ BREAKING CHANGES

* update client for standardized v2 API response wrapping (Poweradmin 4.3.0+)

### Features

* update client for standardized v2 API response wrapping (Poweradmin 4.3.0+) ([fca172d](https://github.com/poweradmin/terraform-provider-poweradmin/commit/fca172d9021d52ad72bf5595a7e8f70de3aac37d))


### Bug Fixes

* **ci:** correct release-please action SHA to v4.4.0 ([e634f40](https://github.com/poweradmin/terraform-provider-poweradmin/commit/e634f40edf98e7c564f4fa31b79d10451bad1b21))


### Miscellaneous

* **deps:** bump github.com/hashicorp/copywrite from 0.25.1 to 0.25.2 in /tools ([226f0c6](https://github.com/poweradmin/terraform-provider-poweradmin/commit/226f0c6732c592807d72e991841de7517e782d4c))
* **deps:** bump github.com/hashicorp/copywrite in /tools ([0dc4a23](https://github.com/poweradmin/terraform-provider-poweradmin/commit/0dc4a2376205ab84e79336e2654e19603a3b830a))
* **deps:** bump opentofu/setup-opentofu from 1.0.3 to 2.0.0 in the github-actions group ([66c3e98](https://github.com/poweradmin/terraform-provider-poweradmin/commit/66c3e98937b3d119b7bb7b7ac762ac1a8d13cdfd))
* **deps:** bump opentofu/setup-opentofu in the github-actions group ([38b7e1f](https://github.com/poweradmin/terraform-provider-poweradmin/commit/38b7e1f513ab28644673427b58fac4468faf6f7d))


### Documentation

* remove broken discussions link from CONTRIBUTING.md ([f2b3c4f](https://github.com/poweradmin/terraform-provider-poweradmin/commit/f2b3c4fd4d657f293ac25035f0584804490ccfbc))
* remove CLAUDE.md references and dead discussions link ([52479fc](https://github.com/poweradmin/terraform-provider-poweradmin/commit/52479fc446425c5bb899ac481a90fb638726607d))

## [Unreleased]

## [0.3.0] - 2026-03-22

### Added
- Group resource (`poweradmin_group`) for managing user groups (Poweradmin 4.2.0+)
  - Create groups with name, description, and permission template assignment
  - Import support by ID
- Group membership resource (`poweradmin_group_membership`) for managing group members
  - Add/remove users from groups using composite `group_id/user_id` identifier
  - Import support
- Group zone assignment resource (`poweradmin_group_zone_assignment`) for assigning zones to groups
  - Assign/unassign zones using composite `group_id/zone_id` identifier
  - All group members gain access to assigned zones
  - Import support
- Group data source (`poweradmin_group`) for querying groups by ID or name
- Comprehensive unit tests with mock HTTP server for all API client operations
- Acceptance tests for RRSet resource, User resource, Permission data source,
  Records data source, and RRSets data source

### Changed
- Updated Go version from 1.25.0 to 1.26.0
- Updated CI test matrix from Terraform 1.0-1.4 to Terraform 1.5-1.10
- Added OpenTofu acceptance test job in CI

## [0.2.0] - 2025-11-10

### Added
- RRSet resource (`poweradmin_rrset`) for DNS-correct record management
  - Manages multiple records with same name and type as a single unit
  - Matches PowerDNS RRSet behavior for atomic record updates
  - Full support for priority field in MX, SRV, and other record types
  - Supports disabled flag per record
- RRSets data source (`poweradmin_rrsets`) for querying zone RRSets
  - List all RRSets in a zone
  - Filter by record type
  - Returns complete RRSet data including all records with priorities
- Records data source (`poweradmin_records`) for querying zone records
  - List all records in a zone
  - Filter by record type
- Bulk operations API client for atomic multi-record operations
  - Supports create, update, and delete actions in single transaction
  - Available through Go client API for custom implementations

### Enhanced
- Improved master server validation for slave zones
  - Support for custom ports: `192.0.2.1:5300`
  - IPv6 with ports (requires brackets): `[2001:db8::1]:5300`
  - Multiple masters with mixed formats: `192.0.2.1:5300,[2001:db8::1]:5300`
  - Updated schema documentation with all supported formats

### Documentation
- Added comprehensive examples for new RRSet resource
- Added examples for RRSets and Records data sources
- Updated slave zone examples with new master server formats
- Added bulk operations usage guide for advanced scenarios

## [0.1.1] - 2024-11-04

### Fixed
- Removed non-functional 'dev' API version option (endpoint does not exist in Poweradmin)
- Clarified that only v2 API is supported (Poweradmin 4.1.0+)
- Updated all documentation to accurately reflect supported API version

### Documentation
- Updated README.md to remove references to unsupported v1 and 'dev' API versions
- Updated DEVELOPMENT.md compatibility section
- Updated provider schema description for api_version parameter

## [0.1.0] - 2024-11-03

### Added
- Initial provider implementation with Terraform Plugin Framework
- Zone resource (`poweradmin_zone`) for managing DNS zones
  - Support for MASTER, SLAVE, and NATIVE zone types
  - Import support by ID or name
  - Template support during creation
- Record resource (`poweradmin_record`) for managing DNS records
  - Support for all DNS record types (A, AAAA, CNAME, MX, TXT, SRV, NS, PTR, etc.)
  - TTL configuration with sensible defaults
  - Priority support for MX and SRV records
  - Import via `zone_id/record_id` format
- User resource (`poweradmin_user`) for managing Poweradmin users
  - Username, password, and profile management
  - Active/inactive status control
  - Permission template assignment
  - LDAP support
- Zone data source (`poweradmin_zone`) for querying existing zones
- Permission data source (`poweradmin_permission`) for querying permission templates
- Dual authentication support (API key and HTTP basic auth)
- Comprehensive acceptance tests for zones, records, and data sources
- Auto-generated documentation using terraform-docs
- GoReleaser configuration for multi-platform builds
- GitHub Actions workflows for testing and releases
- OpenTofu compatibility (1.6+) alongside Terraform (1.0+)

### Changed
- Updated default API version to v2 (for Poweradmin 4.1.0+)
- Enhanced client with user and permission management capabilities

[Unreleased]: https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.3.0...HEAD
[0.3.0]: https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.2.0...v0.3.0
[0.2.0]: https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.1.1...v0.2.0
[0.1.1]: https://github.com/poweradmin/terraform-provider-poweradmin/compare/v0.1.0...v0.1.1
[0.1.0]: https://github.com/poweradmin/terraform-provider-poweradmin/releases/tag/v0.1.0
