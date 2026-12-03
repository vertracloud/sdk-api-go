# Changelog

## [0.5.1](https://github.com/vertracloud/sdk-api-go/compare/v0.5.0...v0.5.1) (2026-12-03)


### Features

* **vertracloud:** read region moves of apps and databases ([f5f211b](https://github.com/vertracloud/sdk-api-go/commit/f5f211b17e54d9d2c94988c032cd806dea1ea62e))

## [0.5.0](https://github.com/vertracloud/sdk-api-go/compare/v0.4.5...v0.5.0) (2026-11-27)


### ⚠ BREAKING CHANGES

* ApplicationCreateParams, ApplicationCreateFromImageParams and DatabaseCreateBody no longer have Node, and ErrCodeNodeNotAllowed / ErrCodeNodeNotInRegion were removed. Node in responses is the server name.
* Application.Cluster, Database.Cluster, ApplicationCluster and DatabaseCluster were removed.

### Features

* node removed from creation params ([22ee0e9](https://github.com/vertracloud/sdk-api-go/commit/22ee0e98eac22cb2df9cba9c21e7a684df7efa26))
* region and node replace cluster ([569c9b5](https://github.com/vertracloud/sdk-api-go/commit/569c9b558d1f074b6e7d8d39c82a072d633a8b32))

## [0.4.5](https://github.com/vertracloud/sdk-api-go/compare/v0.4.4...v0.4.5) (2026-11-25)


### Features

* add next_metrics realtime event type ([d37c4d0](https://github.com/vertracloud/sdk-api-go/commit/d37c4d07df2a267e45d7e18a8a64d7db4656acf3))

## [0.4.4](https://github.com/vertracloud/sdk-api-go/compare/v0.4.3...v0.4.4) (2026-11-24)


### Features

* auto restart, one-time database passwords, live metrics and metric events ([f70763f](https://github.com/vertracloud/sdk-api-go/commit/f70763f52b7bd11130978309aecfc40af6f2d472))

## [0.4.3](https://github.com/vertracloud/sdk-api-go/compare/v0.4.2...v0.4.3) (2026-11-20)


### Features

* **databases:** expose restore_job_id and describe immediate reset and delete ([b306877](https://github.com/vertracloud/sdk-api-go/commit/b3068773b3ad13247c7296143bcc965f9346dfa4))
* **plans:** report daily app and database backups separately ([b5dcccc](https://github.com/vertracloud/sdk-api-go/commit/b5dcccc42f6181becd14ac610409e421fe2703cd))
* **snapshots:** add DownloadToFile to stream a snapshot into a file ([ea1ff31](https://github.com/vertracloud/sdk-api-go/commit/ea1ff31839077dd854825f8c829d47fb917e7ba8))
* **snapshots:** follow snapshots and restores as jobs ([4703c35](https://github.com/vertracloud/sdk-api-go/commit/4703c3526f638ad06c3981a73bc31b825e3cf104))
* **stacks:** snapshot and restore stacks as jobs ([88b0227](https://github.com/vertracloud/sdk-api-go/commit/88b0227d3048a198be68d9217e4facab33688b4f))

## [0.4.2](https://github.com/vertracloud/sdk-api-go/compare/v0.4.1...v0.4.2) (2026-11-11)


### Features

* **images:** rebuild an image from its current source ([c1d7a31](https://github.com/vertracloud/sdk-api-go/commit/c1d7a31ff31923a856911a88e04367b48b1ee97b))

## [0.4.1](https://github.com/vertracloud/sdk-api-go/compare/v0.4.0...v0.4.1) (2026-11-03)


### Features

* add web analytics methods ([c32f424](https://github.com/vertracloud/sdk-api-go/commit/c32f4246e2e81606aad58185c1a3b94b87990cc9))

## [0.4.0](https://github.com/vertracloud/sdk-api-go/compare/v0.3.3...v0.4.0) (2026-11-01)


### ⚠ BREAKING CHANGES

* drop PlanGrid and the grid field of the plans catalog
* replace UserPlanName with PlanName and drop cluster 3

### Features

* drop PlanGrid and the grid field of the plans catalog ([e0e5236](https://github.com/vertracloud/sdk-api-go/commit/e0e5236306c38677f4481361688f1bc1af79bcdd))
* replace UserPlanName with PlanName and drop cluster 3 ([f819bad](https://github.com/vertracloud/sdk-api-go/commit/f819badfd71cca48706a882923264d9fb2e91b22))
* support the new plans, plans listing and order quote ([0eb9967](https://github.com/vertracloud/sdk-api-go/commit/0eb99676ab02587ef6e1ae0831e733480f5a4df0))

## [0.3.3](https://github.com/vertracloud/sdk-api-go/compare/v0.3.2...v0.3.3) (2026-10-30)


### Features

* add locked_deploy_settings to applications ([2f7e45d](https://github.com/vertracloud/sdk-api-go/commit/2f7e45d762dc45a3a9513ec1a2c7ede5660205b3))
* add templates and stacks resources ([327706f](https://github.com/vertracloud/sdk-api-go/commit/327706fb20d1d09d068ebf1a7d628365b84bf115))

## [0.3.2](https://github.com/vertracloud/sdk-api-go/compare/v0.3.1...v0.3.2) (2026-10-25)


### Features

* add images resource and database engine versions ([204092d](https://github.com/vertracloud/sdk-api-go/commit/204092de47db26246b41096d6d5ddd919691d084))

## [0.3.1](https://github.com/vertracloud/sdk-api-go/compare/v0.3.0...v0.3.1) (2026-10-22)


### Features

* **apps:** Deno, .NET and Elixir and language on create ([071190f](https://github.com/vertracloud/sdk-api-go/commit/071190f26bab3dfd0a11fbf8f21ec64245db1f21))
* **apps:** remove CleanupOldRuntimeLanguage from the restart body ([cf2765d](https://github.com/vertracloud/sdk-api-go/commit/cf2765d8d97ce20949388b836866e2801e430b20))

## [0.3.0](https://github.com/vertracloud/sdk-api-go/compare/v0.2.2...v0.3.0) (2026-10-22)


### ⚠ BREAKING CHANGES

* plan names and multiple custom domains per app

### Features

* plan names and multiple custom domains per app ([9524c03](https://github.com/vertracloud/sdk-api-go/commit/9524c03c9efecf3fae0fac3b845c764a2471deef))


### Bug Fixes

* mask the API key when the client is formatted ([015e7ef](https://github.com/vertracloud/sdk-api-go/commit/015e7efd5d472d3ecf17b0035a603d601ddab6bb))
* reject empty and dot path segments before sending a request ([ee67285](https://github.com/vertracloud/sdk-api-go/commit/ee6728527899199a0ffb406e7c6e80689a473fc7))
* **rest:** drop credentials when a redirect leaves the original origin ([28ade71](https://github.com/vertracloud/sdk-api-go/commit/28ade714cb493e86963b8b5049884217ad4873c5))

## [0.2.2](https://github.com/vertracloud/sdk-api-go/compare/v0.2.1...v0.2.2) (2026-10-18)


### Bug Fixes

* **apps:** support async app creation with building status and WaitUntilReady ([53bc8f8](https://github.com/vertracloud/sdk-api-go/commit/53bc8f88de74394651e6528455bfbb79a9f0bc24))

## [0.2.1](https://github.com/vertracloud/sdk-api-go/compare/v0.2.0...v0.2.1) (2026-10-15)


### Features

* **blob:** add RenameOnConflict to Put and Copy ([196985d](https://github.com/vertracloud/sdk-api-go/commit/196985d585a621ae672ab42b1e66e1a4020c926a))

## [0.2.0](https://github.com/vertracloud/sdk-api-go/compare/v0.1.5...v0.2.0) (2026-10-15)


### Features

* add Blob Storage client ([c2426d4](https://github.com/vertracloud/sdk-api-go/commit/c2426d47f4c6cb4e9f40d035ae43024006636348))
* add ExpiresAt to Pix payment and order status ([d5f2594](https://github.com/vertracloud/sdk-api-go/commit/d5f25940708cf0fc28cb24d104f3766530e56996))
* web_content on blob custom domains ([4c9f77d](https://github.com/vertracloud/sdk-api-go/commit/4c9f77ddea03f3d71b4b7620454cc931124aecf2))

## [0.1.5](https://github.com/vertracloud/sdk-api-go/compare/v0.1.4...v0.1.5) (2026-10-12)


### Features

* **apps:** add FirstStartedAt to Release ([f03bf54](https://github.com/vertracloud/sdk-api-go/commit/f03bf54f611a3d2549b5e0d05304b5298bd5cfca))
* **apps:** release history and upload message ([eebe958](https://github.com/vertracloud/sdk-api-go/commit/eebe9581c47cfb5fa64fec043ce5b260b6e41c2b))
* **apps:** rollback preview, rollback and deploy settings ([db5c72f](https://github.com/vertracloud/sdk-api-go/commit/db5c72fe2e0b30f6bf3c5443023fc240badb148c))

## [0.1.4](https://github.com/vertracloud/sdk-api-go/compare/v0.1.3...v0.1.4) (2026-10-10)


* release 0.1.4 ([c7eceff](https://github.com/vertracloud/sdk-api-go/commit/c7eceffb6f381f360d76a4586ead4698a4549977))


### Features

* **apps:** add destination path option to file upload ([378f470](https://github.com/vertracloud/sdk-api-go/commit/378f4704c59b8cb4e43474661d233c98db676745))

## [0.1.3](https://github.com/vertracloud/sdk-api-go/compare/v0.1.2...v0.1.3) (2026-10-05)


* release 0.1.3 ([1276150](https://github.com/vertracloud/sdk-api-go/commit/12761506fdd85276d86c2a94a836e53d057a1708))


### Features

* **billing:** billing details, card provider and new order fields ([d042196](https://github.com/vertracloud/sdk-api-go/commit/d04219681791737bb88f475708437b92a278d9a1))

## [0.1.2](https://github.com/vertracloud/sdk-api-go/compare/v0.1.1...v0.1.2) (2026-09-30)


### ⚠ BREAKING CHANGES

* remove AutoRestart field from the application contract

* release 0.1.2 ([cc4a136](https://github.com/vertracloud/sdk-api-go/commit/cc4a136fd7639ca238520860466ff8247c68fa44))


### Features

* remove AutoRestart field from the application contract ([a27ebd1](https://github.com/vertracloud/sdk-api-go/commit/a27ebd1adb708f49ed06c8527a0b38c2de14ae06))

## [0.1.1](https://github.com/vertracloud/sdk-api-go/compare/v0.1.0...v0.1.1) (2026-09-23)


### Bug Fixes

* drop resource-organization segment from folder and favorite routes ([f73fcbf](https://github.com/vertracloud/sdk-api-go/commit/f73fcbf40bb0132b1e711344264850aa11bff8db))

## 0.1.0 (2026-09-23)


### Features

* add request helpers and nullable fields ([aac9b01](https://github.com/vertracloud/sdk-api-go/commit/aac9b018dbb8d1aa48eca0ef317bb3ef0aa712ab))
* add VertraClient with apps, databases, snapshots, account, workspaces, billing and status services ([707fe6c](https://github.com/vertracloud/sdk-api-go/commit/707fe6c8c1674edd844fdda802e2f33b15cd49a2))
* **rest:** add HTTP client with API key auth and typed errors ([4f69b2c](https://github.com/vertracloud/sdk-api-go/commit/4f69b2c48964c56cf1a7a086f820da1cf022aeef))
* **rest:** add realtime log streaming over SSE ([c52cba1](https://github.com/vertracloud/sdk-api-go/commit/c52cba14870dfddd1cc288614d92b18eb3ee9b55))
