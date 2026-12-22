# Changelog

## [0.3.0](https://github.com/neotmiravsego/ai-for-developers-project-387/compare/v0.2.0...v0.3.0) (2026-12-22)


### Features

* **booking:** Владелец видит тему разговора у соответствующей предстоящей встречи ([#9](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/9)) ([a61346e](https://github.com/neotmiravsego/ai-for-developers-project-387/commit/a61346e43af55d467855b2e24749a7c52a76d6e8))
* **booking:** Гость указывает необязательную тему разговора при подтверждении брони ([#8](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/8)) ([28e446a](https://github.com/neotmiravsego/ai-for-developers-project-387/commit/28e446a1eb25ed3429397455b90312e11683a4ea))
* **booking:** добавить тему разговора при бронировании ([#6](https://github.com/neotmiravsego/ai-for-developers-project-387/issues/6)) ([79fd264](https://github.com/neotmiravsego/ai-for-developers-project-387/commit/79fd2642f53a37d07b954e9c6e73bc0871b49ff1))

## [0.2.0](https://github.com/neotmiravsego/ai-for-developers-project-386/compare/v0.1.0...v0.2.0) (2026-12-16)


### Features

* **docker:** package application in a multi-stage Docker image ([#29](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/29)) ([334dd13](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/334dd13bc939108b0050fd388dbcc652a4658f88))
* **docker:** package Go and React for Render ([#29](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/29)) ([9e53de0](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/9e53de0e2dee0bb40ded2121f06debe606342342))
* **server:** serve production frontend and preserve API routing ([#29](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/29)) ([042e808](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/042e808ad89fb023de0bcabbd26a7bdfd499333d))

## 0.1.0 (2026-12-16)


### Features

* **backend:** compute availability with SQLite bookings ([#20](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/20)) ([188a9ad](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/188a9ad9a370c65e74c2ead4c2371a644e5d7a89))
* **backend:** create meeting types with validation and schedule config ([#19](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/19)) ([54ca276](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/54ca27653a3bd8007a4993191ad99dcb3a6ff975))
* **booking:** reserve guest slots atomically ([#21](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/21)) ([4d9cc90](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/4d9cc90fccced803264eded67826fba9496e7bc1))
* **booking:** show upcoming meetings on the owner dashboard ([#22](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/22)) ([b2a85ba](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/b2a85ba83d56e4c8d5b71ea44620e5c10dd09a1c))
* **contract:** add createMeetingType operation ([#19](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/19)) ([42714c6](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/42714c69b972f6d8ac236b215f32902de8231cb3))
* **contract:** add getAvailability operation ([#20](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/20)) ([5c0b061](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/5c0b0610cd1d6721b5a21327d74acc1f46324bd8))
* **contract:** implement meeting type catalog ([#18](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/18)) ([cb67b9e](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/cb67b9ea961f811eedb5099abd631714a5f90d72))
* **frontend:** add meeting type availability page ([#20](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/20)) ([97f98be](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/97f98bea22258644d10a4195cb3a6aabd636175d))
* **frontend:** add owner meeting type creation form ([#19](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/19)) ([a9090b3](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/a9090b3469cee11f5cde69b8f906ca743edb4f35))
* implement booking calendar specification ([fa8e408](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/fa8e408ef3d58be5bd1e8a5e7a9fe73ad47a54ac))
* **owner:** paginate past bookings ([#23](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/23)) ([2dda223](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/2dda223d7b47b1cd9b82902ef5972455152cbfd1))


### Bug Fixes

* **booking:** address implementation review findings ([#2](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/2)) ([8f3cc4a](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/8f3cc4ae5d64a537e81c7df8625a85a17e4ae510))
* **ci:** use supported Playwright runner ([#18](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/18)) ([3fe965a](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/3fe965a0d4685f0e87399b018342673aeb758014))
* **e2e:** wait for availability requested after reload ([#20](https://github.com/neotmiravsego/ai-for-developers-project-386/issues/20)) ([a987170](https://github.com/neotmiravsego/ai-for-developers-project-386/commit/a9871706eef2a2db71a778aecee32c8fdb3492dd))
