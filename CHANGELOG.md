# Changelog

## [2.2.0](https://github.com/Al3xanderMakunin/vps-manager-tui/compare/v2.1.0...v2.2.0) (2026-11-29)


### Features

* добавить переход в подкаталоги анализатора диска ([98f1ac8](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/98f1ac88c5600ac92dbefc1225577afdbc433946))
* перенести анализатор диска в Go ([dd43a2e](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/dd43a2e058b2ba2b8de9c5ac9783c6d5d3a952f0))

## [2.1.0](https://github.com/Al3xanderMakunin/vps-manager-tui/compare/v2.0.0...v2.1.0) (2026-11-29)


### Features

* добавить установку Beszel Agent ([379e374](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/379e37450a714f883e0bd98a714b37947e9f7b2e))
* добавить установку Docker в сервисное меню ([7507d48](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/7507d48e664565aaac8a4fd2b5ce157e9320b63c))
* добавить установку кастомного MOTD ([752a0f6](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/752a0f6fa1a633607f9bb33b3a50433a1c9b5362))
* перенести диагностику серверов Skynet в Go ([46a9713](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/46a97135041d40d5407b6ed95b04af802d5eed23))
* перенести очистку архивов системного журнала в Go ([3ba68ea](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/3ba68ea635cb13609b9e3578fe0a0190a81ded18))
* перенести очистку кэша APT в Go ([2d854de](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/2d854deab2956cbc0a3ec1cd42163919f1b24d05))
* перенести просмотр состояния ОЗУ и swap в Go ([0ab3e46](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/0ab3e460a2b3f1e289d12867238fe014706ed984))

## [2.0.0](https://github.com/Al3xanderMakunin/vps-manager-tui/compare/v1.3.0...v2.0.0) (2026-11-29)


### ⚠ BREAKING CHANGES

* удалены Bash-версия, переходы к её сценариям и флаг --bash-manager.

### Features

* добавить английскую версию лендинга ([5534807](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/5534807654b0305e0e6d0e4b81a9d9d314325f44))
* добавить выбор языка при запуске ([768b399](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/768b399e6b285c04ea5b44272b58ce08a8cbb05c))
* перейти на самостоятельную Go-версию ([ff46f9a](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/ff46f9a258957dda8ccb613bee9a87f8bafab7d9))

## [1.3.0](https://github.com/Al3xanderMakunin/vps-manager-tui/compare/v1.2.0...v1.3.0) (2026-11-29)


### Features

* добавить редактирование и удаление серверов в Go ([de4ac36](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/de4ac36121d5403877d1dfce3451ad2b6097e8f9))
* открыть сценарии Bash из меню Go ([c7b908d](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/c7b908d98a9f3bef1d1190824028022da4408929))
* перенести просмотр журнала в Go ([294d96e](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/294d96e59a707eaef6486070d071c9fba9981a8a))
* перенести стандартное обновление APT в Go ([07f7c1c](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/07f7c1c571220375b4ed3a3c88ac3761e6353ad5))
* публиковать готовые бинарники Go ([e860e03](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/e860e030bc2739b518eeff40a293f4d8df6fb15e))

## [1.2.0](https://github.com/Al3xanderMakunin/vps-manager-tui/compare/v1.1.0...v1.2.0) (2026-11-29)


### Features

* добавить иконки Lucide и шрифты Inter и Manrope ([5985dff](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/5985dff78e4f11fda10f3c5a55045ca53b05d88e))
* добавить первый экран менеджера VPS на Go ([ed7487d](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/ed7487db70af175c96f350c3b9c990b71504a939))
* добавить установщик и запуск Go-версии ([404b7bb](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/404b7bb372e275d6369b072e5d394cf77a6c35d9))
* перевести лендинг на shadcn/ui ([ecb1db8](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/ecb1db82830119a9fb24bdb1bc1812f8759375ad))


### Bug Fixes

* добавить favicon на лендинг ([146a8b8](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/146a8b8930241d8040acf2f495e4e53c900d4fbb))
* добавить отступы под заголовками установки ([918cfd9](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/918cfd944c3be13c4f46dc5abc0b92346ce094d4))
* добавить плавную прокрутку по якорям лендинга ([8426dba](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/8426dbae04c5c97309c2be0b6c7499a60d991b61))

## [1.1.0](https://github.com/Al3xanderMakunin/vps-manager-tui/compare/v1.0.0...v1.1.0) (2026-11-29)


### Features

* добавить интеграцию с Telegram-ботом ([4db7ff9](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/4db7ff9187384c368d3f6764df971f8dd507d212))
* добавить пользовательские Bash-скрипты по ссылке ([9c2348b](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/9c2348b8c62b0214276315f535a4bda47ee9dacc))
* уведомлять в Telegram о новых релизах ([7c11ead](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/7c11eadc1fdd846ce4b6e7d035275bd161003c67))


### Bug Fixes

* добавить выход из главного меню по Ctrl+C и Ctrl+D ([e3785cb](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/e3785cb3969a873afc11d48ee91023866f241197))
* привязать обновления VPS Manager к релизам ([798496c](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/798496c9c6eb8580b56bab1c15b8f95ce866faa1))
* убрать из меню пункты в разработке ([d10730c](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/d10730c86478151ae362f0661e1b4edcf788a363))
* убрать прощальную фразу при выходе ([cdafcfc](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/cdafcfca5b163b639667d53c7bc28c30f15e0b95))

## 1.0.0 (2026-11-29)


### Features

* **core/ui:** стабилизация инфраструктуры и UX-полировка (Golden Standard 2026) ([628bdee](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/628bdee3703d08c47cbecff1edbcf38d1985c6be))
* **gateway+core:** v3.025 — стабилизация лендинга, UX-фиксы ([69a33cd](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/69a33cd9c0fd6027f04cf251cb192c0ecec1be9b))
* **gateway+skynet:** v3.022 — favicon override, uninstall fix, wizard defaults ([ada3b65](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/ada3b65ebc035c0fc08cd50ee8969b3538f3a007))
* Refactor and bugfixes from Gemini session ([c17a08a](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/c17a08ac9be33f44d07d745680458e9517be00ff))
* **security:** масштабное обновление UI Fail2Ban и гибкое управление правилами 🛡️🤖 ([37bc717](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/37bc7174ec2f78cde2b18e87faaef232c88fcfe2))
* **services:** авто-установка внешних инструментов (SysBench, iperf3 и др.) ([9ba1ca3](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/9ba1ca318538dc848cde9752f61d83d2d41d590f))
* **skynet+gateway:** sync fleet context, fix favicon & wizard defaults ([de36b40](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/de36b40342f57a62d25fde486501b14a38e372e3))
* **updater:** интеграция мульти-модульного автообновлятора v2.0 💣 ([9a6b6ef](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/9a6b6efc8bf5028e6b746d4b21e59e1011da7f3a))
* **vpn-gateway:** integrate gateway module UX hardening and payment return toggle ([132144a](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/132144a697715a6d132b2adcfa667696f87b9097))
* Интеграция белого списка (Whitelist) и исправление багов шейпера ([a5508f2](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/a5508f27b69d7a337e51ce32eadcfa42e1e08744))
* Интеграция белого списка (Whitelist) и исправление багов шейпера ([0183f52](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/0183f5219f1fab5a4a05d13a097fa5926dfcb037))
* Интеграция белого списка (Whitelist) и исправление багов шейпера ([204aab1](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/204aab10ef2f7d5e136c47d917924937e6a7d9de))
* Интеграция белого списка (Whitelist) и исправление багов шейпера ([32428d4](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/32428d483cd40079859031d1c61c5a4744fc3f18))
* настроить автоматические релизы ([bd25a29](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/bd25a29e5168e72dbe2ab872e46fe6794c2bf5b0))


### Bug Fixes

* **fail2ban:** resolve bash syntax error in get_jail_var AWK block with portable quoting ([cd3ba07](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/cd3ba07dd9f37fd01ad2cf9a1bdb28710bde2824))
* **scanner:** use latest Go (&gt;=1.26) instead of pinned go1.22.1 ([197858e](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/197858e594c17ff7a0c20cec729210ef70597753))
* **scanner:** свежий Go (&gt;=1.26) вместо захардкоженного go1.22.1 — сборка RealiTLScanner ([bbb9662](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/bbb96623440c8751b8234f7b12d97dd8bd887d9b))
* **security:** execute systemctl is-active directly without sudo wrapper ([165f605](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/165f60598c5af168bd28541c914418bf67e96e85))
* **security:** execute systemctl is-active directly without sudo wrapper ([9bef93d](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/9bef93ddb84a473ef54005489e192cfa70f2eade))
* **shaper:** xanmod bpftool + ложный success при сбое движка ([635e417](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/635e4175ddc680900a8593c05282e6cc9b1ec5c6))
* **shaper:** подтягивать заголовки перед разбором — на virtio-net UDP не ограничивался ([99208d1](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/99208d1a51a27509c3df5abc9a1ac76ea9b009fe))
* **shaper:** подтягивать заголовки перед разбором пакета ([c06a35d](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/c06a35db606dad7371dd1e6d64710d1414dc5c57))
* **shaper:** подтягивать заголовки перед разбором пакета ([24301a3](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/24301a3f0c517c7538ef9ba01dac8763caf4e3d6))
* **skynet:** Интерактивность терминала и логика паролей ([5680668](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/568066831c0338f817a8896d65e8ff08837f82c9))
* **skynet:** исправление бесконечного цикла установки ключей и стабилизация SSH ([3691e63](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/3691e6331d24a1a8262fc4a8540ae742a715c105))
* **skynet:** слияние контекста GWL на серверах с NOPASSWD sudo ([9ba1ca3](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/9ba1ca318538dc848cde9752f61d83d2d41d590f))
* **skynet:** сохранение SSH/Sudo пароля в базе для всех пользователей ([8aa87f2](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/8aa87f25544e4466780f0cbe9c86917b420a53f4))
* **skynet:** умное слияние Глобального Белого Списка по IP ([baff056](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/baff056783f2d9393bf2aee91cb83b27a5691c16))
* **ui:** исправлен захват пароля в переменные (ask_password) ([0c69fa0](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/0c69fa032d4502f58de5f40ee26032c9491779bf))
* **ui:** исправлен захват пароля в переменные (ask_password) ([73a9482](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/73a948275e457201a2a9da564a1cb42f34b103bd))
* **ui:** убран двойной запрос Enter при синхронизации Шейпера ([5d65861](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/5d658610700550725e63df12160db655fc9030c7))
* **v3.021:** vpn_gateway + kernel + dashboard — комплексный патч ([b92a1a8](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/b92a1a8073c90da70e66fed4831b60404f7e52f4))
* **v3.021:** vpn_gateway + kernel + dashboard — комплексный патч ([d1c68e6](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/d1c68e6a6faf2db7d1a6ced0e4c32bb7e67297f0))
* **vgw:** решение проблемы с отсутствующим модулем 'yaml' ([f6c8dd1](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/f6c8dd198124b4b9ff7307c2bb0ad6facbf4cbe1))
* **vpn_gateway:** auto-create gateway.yml from template if missing (git pull wipes it); feat: CSS injection for Bedolaga-Cabinet offer description line breaks ([52d2f52](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/52d2f521a7ac1e383eee39a304432d6470cb82ba))
* **vpn_gateway:** улучшение UX и надёжности маскировщика Bedolaga ([fa00566](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/fa005666ed6c7e8fe7b32091a7354b4d057b8754))
* исправить синтаксическую ошибку в full-test.sh (незакрытая кавычка в echo + сломанный fi) ([65d22fb](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/65d22fb9f49a320e79567d329d47947c08f8152f))
* устранение критических ошибок после обновления (v3.032) ([41efc0c](https://github.com/Al3xanderMakunin/vps-manager-tui/commit/41efc0cfabfd73b6611a74e4d4d271112ee86a5a))
