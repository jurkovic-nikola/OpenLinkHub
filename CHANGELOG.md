## 2026-12-17

* lncore html update (08da9146)
* scuf battery (2d9b479c)
* Merge pull request #614 from do4k/fix/lncore-api-bulk (7455d775)

## 2026-12-16

* Merge pull request #618 from mdmatthias/fix/slipstream-sleep-confirm (4e414695)

## 2026-12-14

* slipstream: confirm inactivity before putting a device to sleep (6a53dd81)

## 2026-12-12

* lncore: expose device object and support bulk RGB updates (a3630931)

## 2026-12-11

* k57 rgb cluster https://github.com/jurkovic-nikola/OpenLinkHub/issues/613 (cad8201d)

## 2026-12-09

* readme update (af98feb3)
* scuf cpu fixups (5dbfc286)
* Merge pull request #611 from CerclePython59/fix-scuf-handle-leaks (07326499)

## 2026-12-08

* SCUF Envision Pro (V1 + V2): close leaked hidraw handles (af97e360)
* k70 rgb https://github.com/jurkovic-nikola/OpenLinkHub/issues/609 (e4b2d251)
* readme update (36bd5db5)

## 2026-12-06

* initial uhwmon integration (b8e8dca8)

## 2026-12-05

* battery uhid (48053d63)

## 2026-12-02

* macro repeat https://github.com/jurkovic-nikola/OpenLinkHub/issues/606 (039b1df6)

## 2026-11-29

* changelog (84cdcb03)

## 2026-11-28

* recover non-internal profiles (5cf1722f)
* temperature graph fixups (9bf72b42)

## 2026-11-27

* missing headers, typos (4e63b6a4)
* mark new profiles as non-internals (d5064f7e)

## 2026-11-26

* typos (da2083a9)
* h60i rgb pro xt (e9f543f8)

## 2026-11-25

* Merge pull request #602 from trollingmemz-jpg/fix/multi-dimm-openrgb (5d6a8df1)
* Fix duplicate OpenRGB controller serials for multiple DIMMs (278f52ce)

## 2026-11-23

* Merge pull request #597 from fredericnoel/add-k70lux-fr-layout (160ca931)
* text macro changes (e90ad40c)

## 2026-11-22

* Fix French K70 LUX layout geometry and update to version 2 (5e255173)
* Add French AZERTY layout for Corsair K70 LUX (cae24525)

## 2026-11-21

* sabre v3 pro purevector (aa84b9a5)
* changelog (7fce4873)
* fixups (c7d0a593)
* Merge pull request #595 from ThatsR4d/feat/temperature-sources-api (5638a7e7)

## 2026-11-20

* api: add GET /api/temperatureSources (45b1df86)
* Merge pull request #592 from ThatsR4d/fix/scheduler-route (ac77c59a)
* Merge pull request #591 from ThatsR4d/fix/cc-led-mode (43598e01)
* Merge pull request #590 from ThatsR4d/fix/cc-rgb-bulk (83947544)
* Merge pull request #589 from ThatsR4d/fix/rgb-override-speed (f664c927)
* allow channel 0 in profiles https://github.com/jurkovic-nikola/OpenLinkHub/issues/588 (372feafb)
* block internal profiles https://github.com/jurkovic-nikola/OpenLinkHub/issues/587 (a7ccf334)

## 2026-11-18

* server: remove the /scheduler route (2c26d837)
* cc: drop the "led" RGB mode (c2ee3113)
* cc: add UpdateRgbProfileBulk (37b6721e)
* rgb override: accept speeds up to 10 (51447794)

## 2026-11-14

* changelog (4b59c5a2)

## 2026-11-09

* Merge pull request #580 from Worrieddinosaur/feat/numlock-key (3048db0b)
* inputmanager: add Num Lock key (09976d41)

## 2026-11-07

* revert this for now (6fc84cba)
* battery changes (7a07d52f)
* cluster should be available via api (7c3a5204)
* battery changes (eaa4e9dc)
* sabre v2 pro cf https://github.com/jurkovic-nikola/OpenLinkHub/issues/579 (76e6b3f2)

## 2026-11-06

* Merge pull request #578 from Marukooh/nvidia-float-temperature (1efa8b62)
* nvidia: accept decimal GPU temperature from nvidia-smi (e91e51bb)
* fixup (6e5a4e7f)
* Merge pull request #575 from D3LZ-D3LZ-D3LZ/pr/lnpro-temperature-smoothing (97c02138)
* Merge pull request #574 from D3LZ-D3LZ-D3LZ/pr/lnpro-hardware-off (f3979a93)
* Merge pull request #573 from D3LZ-D3LZ-D3LZ/pr/lnpro-custom-led-count (f2ecd11a)
* lnpro: keep temperature smoothing state across frames (8ee64e8f)
* lnpro: add Off hardware lights mode (021576f2)
* lnpro: custom external device with configurable LED count (57424fee)

## 2026-11-05

* fixup (1a8765bd)
* return list of compatible sensors in api (4641cfbc)
* Merge pull request #572 from D3LZ-D3LZ-D3LZ/pr/memory-i2c-symlink (46d8c227)
* Merge pull request #571 from D3LZ-D3LZ-D3LZ/pr/lnpro-usage-page (2c483881)
* memory: resolve i2c device symlinks (52ca5885)
* lnpro: match Lighting Node Pro by HID usage page (dd39c9b1)

## 2026-11-04

* init map (67144e43)
* macro loop https://github.com/jurkovic-nikola/OpenLinkHub/issues/570 (8c24893a)
* dont error out on dongles via api (3123f52d)

## 2026-11-03

* nexus constructor (1b88268c)
* little bugger (8cf266d2)
* strafe key changes (8ca8a815)
* docs update (2a98f023)
* strafe rgb https://github.com/jurkovic-nikola/OpenLinkHub/issues/556 (a07a7c3b)

## 2026-11-02

* readme update (1585563a)
* Merge pull request #565 from PareAttila/main (480f18ce)
* js fixup (d6ae7154)
* readme update (3dade3eb)
* application integration, global profiles (e0b74336)

## 2026-11-01

*    headsetdongle: add PID 2628 (0x0A44) to paired device discovery (e091e16c)
* changelog (a08204cf)

## 2026-10-31

* media player translation (0fa37bf1)
* media player fixup (227e9ec6)
* change api links (63016243)
* reload page upon settings reset (e37703ea)
* widgets: cooling overview, memory stats, profiles switch, storage stats, temperature history (f497090e)
* readme update (19907ea5)
* changelog (efd2bf97)
* xeneon settings reset (dcb63d47)
* xeneon brightness, contrast, backlight, color tone (efdcaf07)
* udev permissions (7b837504)
* kiosk mode button (aca4acc4)
* xeneon edge (0fb6eab0)
* changelog (62b14e4b)

## 2026-10-30

* fill colors (30cb5128)
* lcd fill (0c31a744)
* lcd dots (7c844950)

## 2026-10-29

* galleon 100 sd (3022f830)

## 2026-10-28

* basic dashboard auth and tls (a9f46cbb)

## 2026-10-27

* keyboard profile change / switch (cf73bedb)

## 2026-10-26

* ignore this folder (b2670865)
* docs update (79198e40)
* docs update (52549f4f)
* temperature probes for any lcd https://github.com/jurkovic-nikola/OpenLinkHub/issues/564 (dd8e8e58)
* mobo operating modes (575fec6b)

## 2026-10-25

* devcontainer version bump (f3168ed9)
* missing readme (88f9254e)
* go 1.26 (12896c49)
* close dead handle (d811c2a3)
* psu changes (86e64997)

## 2026-10-24

* changelog (949561e1)
* k70 rgb rapidfire openrgb support (cdc402b5)
* k65 rgb openrgb support (f05d9374)
* k68 rgb openrgb support (12df63d5)
* k65 rgb rapidfire openrgb support (624881e5)
* k95 openrgb support (39158245)
* k57 rgb wireless openrgb support (wired) (1d02f721)
* k95 platinum openrgb support (e346d3df)
* missing profile save (cf0bd11d)
* strafe rgb mk2openrgb support (3402a3eb)
* k60 rgb pro low profile openrgb support (49687fd2)
* k60 rgb pro openrgb support (585922ac)
* k55 openrgb support (b6e781fa)
* k55 rgb pro xt openrgb support (d727e5fb)
* k55 core openrgb support (2abc24cd)
* k55 rgb pro openrgb support (8328ff53)
* k55 core tkl openrgb support (828d86b8)
* k95 platinum xt openrgb support (2623dadc)
* k100 openrgb support (38c386d9)
* k70 rgb lux openrgb support (22ddd3f7)
* k70 rgb mk2 openrgb support (88e3b281)
* k70 core openrgb support (cc66525b)
* k70 max openrgb support (faa0a35f)
* k70 pro tkl openrgb support (wired) (60343d64)
* k70 core tkl wireless openrgb support (wired) (830c42d8)
* k70 core tkl openrgb support (386e4d8c)
* k70 rgb tkl cs openrgb support (354dfad7)
* k70 pro openrgb support (2e8e2ae1)
* k100 air openrgb support (wired) (eecd7831)
* vanguard 96 wireless openrgb support (wired) (cf2839cf)
* vanguard 99 air openrgb support (wired) (6e327438)
* vanguard 99 air fixups (827caa78)
* vanguard 96 pro openrgb support (9c67e9be)
* vanguard 96 openrgb support (f5ad78c2)
* makr 75 openrgb support (a3631c9c)
* clipper pro mini 60 openrgb support (1fcb4dcc)
* k65 pro mini openrgb support (d3fdb5fb)

## 2026-10-23

* 5000t case detection (94042951)
* this is not needed anymore (25fe0611)

## 2026-10-22

* k65 plus openrgb support (wired) (e3cae8cb)
* k70 pro mini openrgb support (wired) (44c9c1f5)
* initial openrgb keyboard support (k65 rgb mini) (3a42ec1e)

## 2026-10-18

* k100 profile switch (c8c1d2a9)
* lcd crash https://github.com/jurkovic-nikola/OpenLinkHub/issues/555 (5fe1d715)
* Merge pull request #554 from UmutBuu/fix/fan-status-0x02 (9d8e2677)

## 2026-10-17

* fix(cc,ccxt): accept 0x02 as connected fan status (zero-RPM) (c3dd2b02)
* Update cc.go (85742b7b)

## 2026-10-13

* allow 0 for mobo header mode https://github.com/jurkovic-nikola/OpenLinkHub/issues/549 (1d3b8495)

## 2026-10-11

* remove Power Supply from device name (HX1000i, HX1200i Power Supply, ...) (9b4169b0)
* cleanup (2a7a1658)
* Merge pull request #545 from xerktech/fix-duplicate-psu (d7bf769f)

## 2026-10-10

* psuhid: skip stale responses instead of failing every later transfer (74799624)
* psuhid: time out unanswered reads and keep refresh state per device (43dce969)

## 2026-10-09

* Export PSU telemetry on the Prometheus endpoint (ff90a090)
* Keep identical serial-less devices apart (two HX1500i PSUs) (52c86a5d)

## 2026-10-06

* changelog (2d772995)
* leftovers (8b419f20)
* leftovers (f086283f)
* docs (869ee92e)
* icue link v2 generic devices (fe92b101)
* nautilus lcd brightness https://github.com/jurkovic-nikola/OpenLinkHub/issues/540 (75d2f330)

## 2026-10-03

* leftovers (27951358)
* init map, invalidate cache, frame delay should clear selected cache (259d6ad5)
* Merge pull request #492 from reinauer/memory2 (e904a459)
* hs80 fixups https://github.com/jurkovic-nikola/OpenLinkHub/issues/539 (4aa4a369)

## 2026-09-29

* k65 rgb mini de version https://github.com/jurkovic-nikola/OpenLinkHub/issues/537 (d7d3eeaf)

## 2026-09-22

* lcd: preserve uploads across profile saves and match GIF names exactly (85379310)

## 2026-07-29

* lcd: decode paletted frames on demand instead of retaining them (2890d557)

## 2026-09-26

* k65 rgb mini upgrade (3f01739f)
* comments (38a11849)
* k95 platinum upgrade process (391c6013)
* revert this... (af0f5b8b)
* check if we actually have active lcd (caefee08)
* typos, missing trnslations (7fa76116)
* fixup (e3909fd3)
* changelog (f45d30b7)

## 2026-09-22

* docs update (a3793195)
* support for 5 inch lcd module (3d3f533a)

## 2026-09-17

* changelog (3abdc3cb)

## 2026-09-15

* missing device ids (ee71c4fe)
* missing device ids (11fec9f0)
* remove this (fbe6bb06)

## 2026-09-13

* Merge pull request #529 from geri1701/void-max-wireless-v2-xbox (2ec3e217)
* Add VOID MAX WIRELESS V2 Xbox support (3e8575f8)
* Merge pull request #514 from hubertges/feature/lighting-node-core-rgb-cluster (982f3452)
* Merge pull request #525 from Str8Anonymous/support-void-elite-wireless-0x0a55 (6220f05f)

## 2026-09-09

* Add support for VOID ELITE Wireless dongle PID 0x0A55 (69873ad8)

## 2026-09-07

* this is slice https://github.com/jurkovic-nikola/OpenLinkHub/issues/520 (b42c6f6a)

## 2026-09-06

* scuf rgb processing https://github.com/jurkovic-nikola/OpenLinkHub/issues/519 (71642222)

## 2026-09-04

* fixups (e0dcd27f)
* fixups (e08495af)

## 2026-09-03

* lt100 color update check (084f5e2c)
* lt100 hardware lights (f8eedcf8)
* sabre v2 button states https://github.com/jurkovic-nikola/OpenLinkHub/issues/516 (34048627)

## 2026-09-02

* xeneon date / time options (d951507c)
* Merge pull request #505 from ksokolowski/k70pro-crashfix-pr (602226c7)

## 2026-09-01

* Merge branch 'jurkovic-nikola:main' into k70pro-crashfix-pr (4fcca4fa)
* fix(k70pro): address review on the KVM re-enumeration guard (567fc1ec)
* leftovers (620dccb9)
* timewarp (7b4bf2eb)
* restore fixup (35e53dcc)
* restore fixup (88a8aed7)
* changelog (4f0a3953)
* xeneon changes (dc45b449)
* backup - restore changes (2af2d13a)
* macro fixup (bee2155d)
* k70 core https://github.com/jurkovic-nikola/OpenLinkHub/issues/513 (840ff0f3)

## 2026-08-31

* fix(cpro, lncore, audio): add buffer guards and fix format string (122c6b2b)
* lighting node core rgb cluster support (004b5345)
* nightsword dpi https://github.com/jurkovic-nikola/OpenLinkHub/issues/511 (dcce89cf)

## 2026-08-27

* harpoon v2 (230c33ab)

## 2026-08-26

* probe temperature fixups (dc02c3fc)
* check packet len https://github.com/jurkovic-nikola/OpenLinkHub/issues/509 (0772cb99)

## 2026-08-25

* vanguard 96 uk layout https://github.com/jurkovic-nikola/OpenLinkHub/issues/506 (03560040)
* k70 pro tkl multi-function knob press, ES layout https://github.com/jurkovic-nikola/OpenLinkHub/issues/507 (f557b699)

## 2026-08-24

* fix(k70pro): survive KVM/USB re-enumeration instead of crashing the process (ebfd8b4e)

## 2026-08-20

* changelog (ba9643d2)
* device desc (48428ce1)

## 2026-08-19

* k55 core rgb https://github.com/jurkovic-nikola/OpenLinkHub/issues/501 (8806e45c)
* void v2 max https://github.com/jurkovic-nikola/OpenLinkHub/issues/478 (5dbabb8b)

## 2026-08-18

* Merge pull request #503 from EricJDev90/vanguard96-g4-bug (c51f820a)
* bump version for vanguard96 and vanguard96w json files (30bd8bf5)

## 2026-08-17

* fix duplicate key 71 on vanguard96 and vanguard96w to resolve inability to change G4 key bindings (4459a02e)

## 2026-08-09

* Merge pull request #497 from l-sola/feature/spec-omega-lighting-node-pro (4d8b6f3a)
* Document tested SPEC-OMEGA lighting setup (c5c54cdd)
* Add SPEC-OMEGA Lighting Node Pro support (0516a8c5)

## 2026-08-08

* dpi steps (6c327403)
* nightsword v2 (8073995d)

## 2026-08-07

* lcd mode check https://github.com/jurkovic-nikola/OpenLinkHub/issues/496 (4a4e9c60)

## 2026-08-05

* sabre v2 wireless update (42ef9ca4)

## 2026-07-31

* sabre v2 wireless update (39463f38)

## 2026-07-29

* Merge pull request #491 from reinauer/flags (afa2f57a)

## 2026-07-27

* lcd: decode animation frames only for the background being rendered (ddd0ac49)
* lcd: replace rather than append when reloading an image (9db29e8d)
* missing id (c26bb62a)
* support for sabre v2 pro mg (7e138d86)

## 2026-07-26

* build: allow -fno-strict-overflow from pkg-config (2e12a089)
* Merge pull request #490 from reinauer/memory (9d2beb60)

## 2026-07-25

* lcd: exclude decoded frame data from JSON output (c8eff002)

## 2026-07-24

* wrong link adapter message https://github.com/jurkovic-nikola/OpenLinkHub/issues/488 (ef5c8804)

## 2026-07-23

* changelog (51ae5180)
* k60 rgb pro packet index (1aeb9c85)
* Merge pull request #484 from GabrieleVolpato/add-k95-italian-layout (41fadc0e)
* Merge pull request #480 from ManuelSigle/add-k60rgbprolp-de-layout (4007557d)

## 2026-07-22

* Add Italian layout for K95 keyboard (91163129)

## 2026-07-21

* Merge pull request #482 from ManuelSigle/add-harpoon-rgb-wireless-dongle (0180c52c)
* Add Corsair Harpoon RGB Wireless dongle (1b1c:1b65) (70b08175)

## 2026-07-20

* Add DE (ISO) layout for K60 RGB PRO Low Profile (87acaf7c)

## 2026-07-19

* Merge pull request #479 from Bayard06/agent/add-k95platinum-fr-layout (a287845a)
* Add French AZERTY layout for K95 Platinum (c3ff4ce5)

## 2026-07-16

* nct6798 support https://github.com/jurkovic-nikola/OpenLinkHub/issues/477 (47cb31c9)

## 2026-07-15

* docs update (eac1af17)

## 2026-07-12

* add date, time, pump rpm in animation lcd mode (49e850d2)
* Merge pull request #472 from tokyis/patch-1 (f16b4f19)

## 2026-07-11

* systemd: reload and retrigger udev before starting service (1ecae7e9)
* Merge pull request #467 from nessgor/patch-1 (3bd85b19)

## 2026-07-09

* Update memory-configuration.md with user mode instructions (36710fc9)

## 2026-07-08

* update deps (6350b3df)

## 2026-07-07

* Update udev rules and service restart command (f8f8ce2a)
* k65 plus wireless knob https://github.com/jurkovic-nikola/OpenLinkHub/issues/466 (1bf109a4)

## 2026-07-05

* labels in sensor names https://github.com/jurkovic-nikola/OpenLinkHub/issues/464 (462b7dd9)

## 2026-07-01

* typo (1cbfa548)
* cone gpu temperature source https://github.com/jurkovic-nikola/OpenLinkHub/issues/460 (e7b1600d)

## 2026-06-27

* multi lcd setup for XD pumps https://github.com/jurkovic-nikola/OpenLinkHub/issues/462 (a6e975cb)

## 2026-06-23

* supported devices, changelog (a68b8b5d)
* support for k60 rgb pro lp https://github.com/jurkovic-nikola/OpenLinkHub/issues/425 (9ba2d645)

## 2026-06-20

* naming, errors (8af5665e)
* process gpu_data field https://github.com/jurkovic-nikola/OpenLinkHub/issues/458 (2488450f)
* external memory metadata (b94f2ed5)

## 2026-06-19

* Merge pull request #453 from HighLibrarian/K95Platinum-BE (dfa55757)
* vengeance rs rgb https://github.com/jurkovic-nikola/OpenLinkHub/issues/454 (382a6762)

## 2026-06-18

* Added Belgian Period Layout to fix non working  backtick and backslash keys (5ddec3af)

## 2026-06-14

* Merge pull request #449 from skelettor/main (62053083)

## 2026-06-13

* changelog (d456b629)
* fixup (34ae0152)

## 2026-06-12

* add French (AZERTY) keyboard layout for K70 Core RGB (8890d96d)

## 2026-06-11

* fixups (03844bf5)
* key states https://github.com/jurkovic-nikola/OpenLinkHub/issues/447 (c8fccad0)

## 2026-06-09

* leftovers (850e62fd)
* clipper pro mini 60 (22ab027e)

## 2026-06-08

* macro loop for vanguard 96 pro and scimitar se https://github.com/jurkovic-nikola/OpenLinkHub/issues/443 (fe0bb7e4)

## 2026-05-31

* cluster update (1f3a9aa7)
* align color and button, static brightness (fe4c7945)
* Merge pull request #428 from stickbug813/feature/color-picker-clean (88ed645d)

## 2026-05-30

* refactor(color-picker): move universal color picker to settings page (de52fbc4)
* port of https://github.com/jurkovic-nikola/OpenLinkHub/pull/431 (7dc11070)

## 2026-05-29

* azerty / qwerty switch https://github.com/jurkovic-nikola/OpenLinkHub/issues/423 (f649fd46)
* scale https://github.com/jurkovic-nikola/OpenLinkHub/pull/424 for commander core lcd devices (bb5c43f0)
* dpi up / down for k100 https://github.com/jurkovic-nikola/OpenLinkHub/issues/432 (3fa3dd9f)
* Merge pull request #427 from stickbug813/feature/headset-auto-switch (405c104d)

## 2026-05-28

* continue if packet is corrupted https://github.com/jurkovic-nikola/OpenLinkHub/issues/434 (ca8aa1c9)
* all commands in heaader (750e7b66)
* Merge pull request #424 from TonyMacDonald1995/main (5c562f50)
* Merge pull request #422 from Alexconquer/add-k70mk2-fr-layout (29cc6866)

## 2026-05-14

* feat(dashboard): universal color picker to set all devices to one static color (b86c9797)
* feat(monitor): auto-switch PipeWire sink when VIRTUOSO XT wired USB connects/disconnects (8f1162c1)

## 2026-05-11

* fix: properly format k70mk2-fr.json and add AltGr legends (549e93eb)
* lcd backlight brightness support for LSH titan aio (d97eaca3)

## 2026-05-10

* feat: add French (AZERTY) keyboard layout for K70 RGB MK2 (aa66f1e9)

## 2026-05-09

* Merge pull request #421 from LJspice/main (dda4aca2)
* Update devcontainer Go version, added missing apt packages (003dc840)

## 2026-05-08

* changelog (8b1ecbba)
* xeneon colors, dynamic values (bff7d17f)

## 2026-05-07

* rgb on/off button - https://github.com/jurkovic-nikola/OpenLinkHub/issues/420 (aac3dff9)
* dynamic xeneon widgets (4ef1c42f)

## 2026-05-06

* xeneon cpu, gpu widgets (9c2f53f6)

## 2026-05-05

* loop thru templates (862fa0fa)
* language update (ae7985f3)
* xeneon template loading per widget (36bc5cea)
* xeneon calendar (c22b48b3)
* xeneon battery panel (59af3854)
* xeneon edge skeleton (74e3d231)
* hs80 max paths (e02449d5)
* hs80 max button https://github.com/jurkovic-nikola/OpenLinkHub/issues/419 (47b4b56c)

## 2026-05-04

* remote installer update (bd3f69e0)

## 2026-05-03

* readme update (75c65e6f)
* changelog (e84e9c6c)
* readme update (0ccdee31)
* remote install (d7c78fb7)
* ccxt pump speed https://github.com/jurkovic-nikola/OpenLinkHub/issues/418 (67a92db4)

## 2026-05-02

* xeneon edge touch for kde (98da5644)

## 2026-05-01

* arc, rain rgb modes for elite, platinum aio (6a0ce63c)
* arc, rain rgb modes for cc, ccxt, cpro, cduo (63b216cf)
* readme update (5bb65907)
* header update (bba1d5d8)
* remove points from temperature profiles (8f5bd010)
* package header update (1218fd92)
* changelog (fbcb41bc)
* mouse position https://github.com/jurkovic-nikola/OpenLinkHub/issues/411 (a6da393c)
* controller update (1ca7fd90)
* mpris dbus client (4c8efc6c)

## 2026-04-28

* missing info (0639edb8)
* initial display detection and settings (e3def7fc)
* void elite wireless https://github.com/jurkovic-nikola/OpenLinkHub/issues/405 (bf23af37)

## 2026-04-23

* k70 core tkl wireless de layout, wireless color packet length (0fba02c2)
* vangaurd 96 wireless key assignment length (c07826d2)
* Merge pull request #409 from IloveeCobrakai/issue-408 (868d6846)
* fix: prevent macro ID collision when deleting entries (a6b5441e)

## 2026-04-22

* changelog (d94f6079)
* vanguard 96 wireless (b575e01a)
* missing knob parsing (6d87c71d)
* more dpi stepping (2964665d)
* dpi stepping https://github.com/jurkovic-nikola/OpenLinkHub/issues/404 (0367ef96)

## 2026-04-21

* changelog (69529614)

## 2026-04-19

* add 0x00 for temperature status (2293a563)
* log temperature packet (3a1bc2e7)

## 2026-04-18

* Merge pull request #400 from x9cf9w73cv7y/main (fd46ef0c)

## 2026-04-16

* Add sudo check for privileged command execution (3c75f2a5)
* Batch privileged operations into a single execution block (83c52588)
* Replace sudo commands with run0 for user space install (3a002f9c)

## 2026-04-14

* template headers (2dedc186)

## 2026-04-13

* xd5 / xd6 should have temperatureProbe set to true (143339c5)

## 2026-04-12

* prevent rgb cluster controller if there is no rgb devices (a23d81a9)
* Merge pull request #398 from sjhddh/perf/precompile-regex (ff55a97b)
* perf: pre-compile repeated regexp patterns into package-level vars (f410621c)
* slipstream polling rate https://github.com/jurkovic-nikola/OpenLinkHub/issues/396 (e48c9b8c)
* fixups (89699520)
* Merge pull request #393 from sjhddh/fix/scheduler-blocking-sleep (28816861)
* scheduler: move initial brightness check into goroutine to avoid blocking callers (83f20bbd)
* rain rgb effect for link system hub (81d6c5f0)
* this should be DE also (7479576f)
* this should be DE also (c3c31ea5)
* k68rgb de layout https://github.com/jurkovic-nikola/OpenLinkHub/issues/392 (e6aa3bc2)

## 2026-04-11

* missing icon (70ba03e9)
* experimental arc for link system mode (3e747a1c)

## 2026-04-09

* changelog (e36c2f37)
* ironclaw se wireless (1e350b04)

## 2026-04-08

* de layout update (88c4c827)
* missing elgato key on vanguard devices (23a4043f)

## 2026-04-06

* hs80 max wireless for xbox https://github.com/jurkovic-nikola/OpenLinkHub/issues/388 (96274aaf)

## 2026-04-05

* sequential colors https://github.com/jurkovic-nikola/OpenLinkHub/issues/384 (e22c9de0)
* fixups (57bb7d66)

## 2026-04-04

* missing lcd ids https://github.com/jurkovic-nikola/OpenLinkHub/issues/383 (1233b659)

## 2026-04-02

* changelog (d472a478)

## 2026-04-01

* K70 PRO RGB TKL SE layout https://github.com/jurkovic-nikola/OpenLinkHub/issues/379 (620317bf)
* load lcd images if lcd exist https://github.com/jurkovic-nikola/OpenLinkHub/issues/380 (a50b0251)
* M65 Pro RGB https://github.com/jurkovic-nikola/OpenLinkHub/issues/375 (526f74e5)

## 2026-03-30

* send empty REQUEST_PROFILE_LIST and REQUEST_PLUGIN_LIST for openrgb sdk clients (af36d7c9)
* readme update (c52331d2)
* update workflow (ec8710ce)
* bump go to 1.25, image, sys and text package versions (34f9d641)
* fixups (52f7e79b)

## 2026-03-29

* cpu, gpu, liquid temp rgb update https://github.com/jurkovic-nikola/OpenLinkHub/issues/376 (fd455243)

## 2026-03-28

* disable syncKeyboardSelectionMode() (5e90cafa)
* flashtap in slipstream (888d4c44)
* slipstream battery level (7c19767c)
* vanguard 99 air (usb, wireless) (01f57216)

## 2026-03-24

* slipstream changes (7112063e)

## 2026-03-23

* check for slipstream sleep status (135705e3)
* filters out unnecessary packets (73e8d1ca)
* multi gpus temperature profiles https://github.com/jurkovic-nikola/OpenLinkHub/issues/372 (1348c45c)

## 2026-03-21

* changelog, readme update (7ba26c32)
* slipstream cleanup (648d7762)

## 2026-03-19

* fixups (d3fef1b9)
* slipstream changes (b0673b15)
* missing close https://github.com/jurkovic-nikola/OpenLinkHub/issues/369 (c6f40693)
* fixups https://github.com/jurkovic-nikola/OpenLinkHub/issues/369 (d6f66ae9)

## 2026-03-18

* slipstream changes (ad7a2c34)

## 2026-03-17

* log build info (b794d82c)
* slipstream, memory changes (f981899d)

## 2026-03-16

* k100 uk layout https://github.com/jurkovic-nikola/OpenLinkHub/issues/364 (63538be7)

## 2026-03-14

* changelog (1bed6889)

## 2026-03-13

* keyboard changes (a066c461)

## 2026-03-12

* leftovers (ec61a323)
* slipstream changes (33efe403)

## 2026-03-11

* dont long unsupported methods (8a4db025)

## 2026-03-10

* vanguard 96 DE layout https://github.com/jurkovic-nikola/OpenLinkHub/issues/362 (d897b253)

## 2026-03-08

* delay queue (a26afd7d)
* commander pro openrgb toggle (1181adef)
* show/hide Add device to dashboard https://github.com/jurkovic-nikola/OpenLinkHub/issues/361 (393e2a07)

## 2026-03-07

* docs update (a792fb8d)
* virtuoso max xbox - https://github.com/jurkovic-nikola/OpenLinkHub/issues/360 (50d66b88)
* dynamic ProfileSwitch (4b5f5572)
* translations (aec6168c)
* Merge pull request #355 from daddyparodz/feat/k95-profile-switch-live-sync (37899531)
* validate rgb cluster (b7456626)
* Merge pull request #356 from daddyparodz/feat/commander-pro-rgb-cluster (26eab751)
* Merge pull request #357 from daddyparodz/feat/memory-runtime-type-validation (9e8add54)

## 2026-03-06

* memory runtime type validation and sku handling (68ae10e5)
* commander pro rgb cluster support (9e5d1118)
* k95 platinum profile switch and live sync toggle (8fa15143)

## 2026-03-05

* lcd image upload (ecf4bd6b)

## 2026-03-04

* Merge pull request #351 from bgstack15/contrib/add-initscript (f92f5b0d)
* improve init script after review (53fb5cee)
* add sysvinit script (537ee94d)
* option to disable headset sleep mode (c3fc6037)

## 2026-03-01

* docs update, cpro rgb kits, initial mobo pwm (5d27075f)

## 2026-02-28

* exclude lcd bytes from json outputs (8f7033d8)
* lnpro.json update (fe58b484)
* k70 pro mini fixups (f55d712e)

## 2026-02-27

* commander pro rgb devices (92747c4f)
* docs, udev update (a1ec9519)
* k65 plus wireless https://github.com/jurkovic-nikola/OpenLinkHub/issues/343 (a9f60db0)

## 2026-02-26

* support for vanguard 96, vanguard 96 pro (6cd04b0b)

## 2026-02-25

* Merge pull request #342 from zorrobyte/fix/nil-deviceprofile-getLedDevices (7c450090)
* Fix nil pointer dereference in getLedDevices() on first startup (3440e75f)
* bulk: - LINK System Hub rgb per temperature probe - Delay cluster rgb generation by 20ms - Delay memory rgb updates by 20ms - Cache static memory packets (ec44babe)

## 2026-02-24

* dont process corsair_psu hwmon sensors (1a1a19cf)

## 2026-02-23

* missing file (11758bf7)
* support for k95 (41aa7c32)

## 2026-02-21

* readme update (f4c5621a)
* sniper press and hold (33c355c3)
* support for sabre v2 pro, ability to enable / disable gamepad in config (2fd2d2d7)

## 2026-02-20

* create gamepad only if scuf exists https://github.com/jurkovic-nikola/OpenLinkHub/issues/337 (8758a1ae)

## 2026-02-19

* header update (632699cd)
* support for DARK CORE RGB PRO SE Gaming Dongle (155499ff)
* missing indicator on initial profile (361b98fa)

## 2026-02-18

* config cleanup (1b852fa8)
* memory cleanup (566b7b72)
* v1 docs (87e41ebd)
* typo (3cf71d8e)
* cleanup of old code, docs update (14dbd7ec)

## 2026-02-17

* support for k65 rgb rapidfire (abb86709)
* k65 rgb mini fr layout (9dddfa99)
* remove debug data (87dbd816)
* missing update (cbf521d7)
* gamepad vibration (c25c993d)

## 2026-02-16

* scuf gamepad (19eec8b5)

## 2026-02-15

* k70 pro tkl de layout (6f07d9d9)

## 2026-02-14

* trigger sniper for all keyboards (d8d32cbf)
* device dispatcher, mouse sniper mode from keyboard (d04e8a95)
* load / save sniper key assignments (1a197c21)
* mouse device type (6a839b4d)
* k70 pro tkl endpoints (70beb3f7)
* Merge pull request #331 from PabloGS/main (21c95fc0)

## 2026-02-13

* German Translation Fixes (6c361aed)

## 2026-02-12

* typo (cf040e67)

## 2026-02-11

* install pulseaudio-utils for docker (53e01f13)
* st100 fixup (e24930d6)
* docs update (33815104)

## 2026-02-10

* logger fixup (2ba17eb2)
* udev rules (17d82d5f)
* bulk: - support for corsair one - commander duo rgb for temperature probe - commander core xt rgb temperature probe (02e8690f)

## 2026-02-08

* include all possible names (4e907078)
* skip processing of corsair_cpro kernel module https://github.com/jurkovic-nikola/OpenLinkHub/issues/319 (b8984859)
* delay device reinit, default theme (84744837)
* exclude devices in runtime https://github.com/jurkovic-nikola/OpenLinkHub/issues/327 (9c0f8b78)

## 2026-02-07

* docs update (29167542)
* cleanup (026b494d)
* console cleanup (9644433e)
* header update (1bf53fe9)
* systemd restart update (a6f2f413)

## 2026-02-06

* changelog (00bfd096)
* support for k70 core https://github.com/jurkovic-nikola/OpenLinkHub/issues/323 (94773e15)

## 2026-02-04

* k100 air macro key repeat https://github.com/jurkovic-nikola/OpenLinkHub/issues/321 (ead66fac)
* k100 dial colors https://github.com/jurkovic-nikola/OpenLinkHub/issues/322 (7e268e73)
* wrong template name https://github.com/jurkovic-nikola/OpenLinkHub/issues/320 (2d2638bd)

## 2026-02-02

* k65 plus battery levels https://github.com/jurkovic-nikola/OpenLinkHub/issues/316 (fa32f11f)
* titan minimum pump speed https://github.com/jurkovic-nikola/OpenLinkHub/issues/315 (98423beb)
* Merge pull request #314 from PabloGS/main (8110781c)

## 2026-02-01

* Update German translations for control dial and backup (20992cec)
* Update German translations for error messages (66aee507)
* Update German translations for various strings (c38b0c70)

## 2026-01-31

* cc speed profiles only for devices with speed (ea9511f8)
* readme update (a74c8249)
* cc template fixup (fe26df0c)

## 2026-01-30

* ccxt template issue https://github.com/jurkovic-nikola/OpenLinkHub/issues/310 (8233eada)
* k70 pro mini de layout (2684e759)
* DE translation diff (daa72054)
* Merge pull request #309 from PabloGS/main (54020909)
* German translation (39f263de)

## 2026-01-29

* multi key selection https://github.com/jurkovic-nikola/OpenLinkHub/issues/308 (c03ca985)

## 2026-01-28

* jc42 for ddr4 temps (fb441b19)
* triggers - https://github.com/jurkovic-nikola/OpenLinkHub/issues/306 (707b767c)
* https://github.com/jurkovic-nikola/OpenLinkHub/issues/306 (2b880959)

## 2026-01-25

* changelog (15f427e8)
* reset color on device amount change (0fe6897b)
* commander pro external rgb strips https://github.com/jurkovic-nikola/OpenLinkHub/issues/304 (d0372ef3)
* lc100 on commander pro - https://github.com/jurkovic-nikola/OpenLinkHub/issues/304 (4fd3a06e)

## 2026-01-24

* add support for themes https://github.com/jurkovic-nikola/OpenLinkHub/issues/303 (58265f68)
* Update codeql.yml (73754d08)
* Update codeql.yml (36434963)
* codeql.yml (49b90e97)
* language update, features, fixes (20fe9e83)
* device labels https://github.com/jurkovic-nikola/OpenLinkHub/issues/301 (ab4ed2e5)
* block override on initial start https://github.com/jurkovic-nikola/OpenLinkHub/issues/301 (5e5205fd)

## 2026-01-23

* https://github.com/jurkovic-nikola/OpenLinkHub/issues/299 fixup (29ffeae9)

## 2026-01-19

* language update (f53849ad)
* language update (ee6ad02b)
* wrong translation key https://github.com/jurkovic-nikola/OpenLinkHub/issues/295 (086bbb76)
* language update (018918bd)

## 2026-01-18

* fixups (9ebe239d)
* language update (1f8e6c9b)

## 2026-01-17

* readme update (47d1c336)

## 2026-01-16

* docker update (477c7d13)
* workflow update (481c35b3)
* old debug (cf68e1e8)
* ui / device changes (3da256bd)

## 2026-01-11

* missing api links (04f56a78)
* remove old files (c47372e2)
* readme update (32b474a2)

## 2026-01-10

* Merge pull request #287 from Beet4/main (80abf69d)

## 2026-01-09

* Add Swedish (SE) keyboard layout for Corsair K100 (de581e0f)

## 2026-01-08

* Merge pull request #286 from LJspice/dockerfile-local (7bcf30fe)

## 2026-01-07

* Change dockerfile to use existing local repo Previously, repo was cloned from github (f1464ec5)

## 2026-01-04

* Merge pull request #285 from maduranma/add-pastel-watercolor-spectrum (1a060d26)

## 2025-12-30

* Added Corsair's pastel watercolor spectrum (74c6b852)

## 2025-12-23

* readme update (ce755a52)

## 2025-12-20

* zone color backend (5d0d95da)

## 2025-12-19

* initial version (6916e7ab)
* support for k65 plus iso https://github.com/jurkovic-nikola/OpenLinkHub/issues/281 (165ca6a3)

## 2025-12-17

* missin rules entry (e6775e95)
* support for glaive rgb (6c3d6694)

## 2025-12-16

* missing function (11a42fe6)
* js fixups (76807c89)

## 2025-12-14

* ability to trigger mouse events on key release (dc4d8f16)
* virtuoso max left / right wheel options (94022b5c)

## 2025-12-13

* device naming (a2ff2898)

## 2025-12-12

* docs update (d6c5e40f)
* support for dark core rgb pro dongle (65974bd6)

## 2025-12-11

* readme update (ef882754)
* toggle dpi on profile change (2c4e398a)

## 2025-12-10

* headset rgb map (ce3ccfe3)

## 2025-12-08

* support for k70 pro (88b60ead)
* mice profile switching (28e54152)

## 2025-12-07

* scimitar profile switch button (83b5285e)

## 2025-12-04

* k70 max de layout (8c1b7a76)

## 2025-12-03

* packet control (4c19e905)
* Merge pull request #275 from JordyProvost/main (812cd158)
* Add Azerty/FR Layout for Corsair K100 (8369c2e3)

## 2025-12-02

* m75 wireless rgb map (ce40695f)
* crashfix (1bf3eecc)
* log slipstream response (1218adb3)

## 2025-12-01

* bulk: - packet control - restart service on failure on immutable - resume from sleep will now Exit(1) and systemd should take care of restart - changes how devices are presented to openrgb (fe3c758e)

## 2025-11-30

* delay on sleep / resume (36b6276a)
* packet control (ebd982dd)
* m55, lt100 openrgb / rgb cluster integration (81ff9003)
* glaive,nightsword,harpoon openrgb / rgb cluster integration (2a62c481)
* sabre pro openrgb / rgb cluster integration (203594d1)
* ironclaw openrgb / rgb cluster integration (1946e965)
* darkstar, nightsabre openrgb / rgb cluster integration (7878c4e7)
* m65 openrgb / rgb cluster integration (56e74af9)
* dark core openrgb / rgb cluster integration (1b11c639)

## 2025-11-29

* changelog (50e7fc58)
* support for virtuoso rgb (2be32d5c)
* scimitar openrgb / rgb cluster integration (3a75d2eb)
* docs update (10d22c93)
* support for m75 wireless (85459be0)

## 2025-11-28

* cleanup controllers after sleep (88039490)
* clear controller list on sleep (601b695a)
* only 1 mode is available (8c7a8d27)

## 2025-11-27

* changelog (e658b5aa)
* rgb map fixup (af072f91)

## 2025-11-26

* fixup (3668162e)

## 2025-11-25

* docs update (0a59bb1a)
* mm700/800 openrgb integration (fe693839)
* support for glaive rgb pro (c6302019)

## 2025-11-24

* move scheduler to settings page (20766a9d)
* hs80 wireless, h100i rgb pro xt (f2623245)

## 2025-11-23

* lcd animation form (a4dadec6)

## 2025-11-22

* changelog (4ee495c0)
* animation background dispose, frame dispose, resize issue (543e6686)

## 2025-11-21

* changelog (6213efb3)
* reset color only if connected (0f34e016)
* gamma brightness correction (2d9a8cfa)
* rgb profile filters (c9dbfd9a)
* fixup for rgb override on wireless (ca8d9164)
* k65 plus slipstream rgb profile (76ca427c)
* gradient color editor, duration, positions (7c340ed9)
* Merge pull request #264 from CajuCLC/feature/docker-package-build (a6e96a8c)

## 2025-11-20

* readme update (ae78b137)
* k100 air rgb change (4bbac064)
* Create docker from release tag (f0aeb1ea)

## 2025-11-19

* changelog (0ca3df78)
* k100 air watercolor changes (6f560ad0)
* fixup for keyboard rgb mode reset (b912c909)
* rgb editor changes, gradient rgb mode (3f2ca407)

## 2025-11-17

* hs80 max wireless (e77c0d3c)
* changelog (e6894e98)
* docs update (076690b1)
* scuf envision pro v2 (d88a3391)
* zero rpm mode (55bf3852)

## 2025-11-16

* changelog (26f1aba8)
* smaller navigation (65f2d7b3)

## 2025-11-15

* changelog (7f538b4a)
* elite aio rgb cluster support (ddc6c1ad)
* psu profile fixups (a63a9eba)
* templates fixup (09835d11)

## 2025-11-14

* support for iCUE LINK HXi SHIFT PSU (ea661153)

## 2025-11-13

* Merge pull request #254 from Reidond/fix/api-json-marshal-issue (e18da357)
* additional product id (e2914e06)
* nautilus lcd cap (49f22455)
* nautilus lcd cap (39097f68)
* fix: hide Instance field from JSON serialization (8ddc6aae)
* key color changes (e6b72ca3)
* keepalive (ce0c1f40)

## 2025-11-12

* leftovers (50a8081c)
* correct packet length (65e0814a)
* color cmd correction for k65 (4eabd1ff)
* k65 rgb mini (f8d02718)

## 2025-11-10

* macro changes (54401121)

## 2025-11-02

* add 3D controller string for GPU detection (eb14bd15)

## 2025-11-01

* fixups (d111ceb1)
* typos (9cde7228)
* virtuoso xt fixups (81000389)

## 2025-10-31

* device types (e94d5fdb)
* scuf envision pro sleep modes, eco mode (a687e1f0)
* scuf envision pro thumbsticks, triggers, wireless mode (9faac176)

## 2025-10-30

* Merge pull request #249 from LJspice/devcontainer (8e58420f)
* Add devcontainer info in readme-BR Translation might not be very good (c0ed1920)
* Add devcontainer for building on immutable (d899763e)

## 2025-10-29

* scuf envision pro mouse emulation (fcba074e)
* immutable installation fixups (3e505bcb)
* k100 layout upgrade (19d64579)

## 2025-10-28

* headset slipstream data parsing (48df89c3)

## 2025-10-27

* scuf envision pro haptic engine init and close (f5914f9d)
* scuf envision pro haptic engine (4c5772d8)
* mouse movement control (cad6bdce)

## 2025-10-26

* pt_BR readme update (cf23166b)
* scuf envision pro battery data (7c65293c)
* scuf envision pro sleep mode (a0182852)
* scuf envision pro sleep mode (63253ad4)
* scuf envision pro js update (d2172338)
* scuf envision pro template data (e3624fd7)
* scuf envision pro mapping setup (b3b1f6b7)
* scuf envision pro mapping data (17c51e96)
* scuf envsion pro brightness slider (9d517b98)
* controller input (3e526a92)
* initial envision pro (b2afb0a3)
* Merge pull request #244 from Xy-1a/patch-1 (3f558ee7)
* Add config file location to README (3b5720be)
* Add usage commands to README (bed66674)

## 2025-10-25

* update keyboard data on profile change (d4ea3008)
* readme update (b623c82b)
* readme update, default config values (4fd14821)
* reset rgb on profile change (39b18616)
* leftovers (5875e57f)
* m65 default sniper button (af968ccc)
* permissions (8a293185)
* virtuoso (38692d4a)

## 2025-10-22

* fmt (8af281ae)
* strafe rgb mk.2 (b2ee5097)
* Merge pull request #241 from GerritFischer/main (3b661513)
* Corrected user profile change API documentation (2d68dc97)

## 2025-10-20

* k95 platinum UK layout (4f339f73)
* Merge pull request #238 from yuriykorchmar/main (8d87b7d0)

## 2025-10-19

* update ru translation (40e27536)
* K70 RGB PRO Belgian keyboard layout (b33a8a19)
* dont init device is request doesnt match response (629ce30b)

## 2025-10-18

* k100 changes, macro changes (3017bc7f)

## 2025-10-16

* k70 lux rgb (8a2f912f)

## 2025-10-12

* virtuoso se dongle battery value (b93db421)
* virtuoso se battery value (7f22c92b)
* Merge pull request #233 from zubkovgb/feature/add-obsidian-1000d (715c66d3)
* Feature: Obsidian 1000D Hub support added (21b6a180)
* k57 slipstream, psu dongle (dda23883)

## 2025-10-09

* remove this (ea97e4f9)
* handle microphone mute properly (227232cc)
* void wireless v2 (cfa488ec)

## 2025-10-08

* missing temperature sensor value (74aebccb)
* hs80 max wireless sidetone (bd94f492)
* virtuoso xt sidetone (3a174e73)
* k55 core tkl rgb (39849db3)

## 2025-10-07

* virtuoso max active noise cancellation, sidetone (70e52bbd)

## 2025-10-06

* switch this to pages (9750e46b)
* virtuoso se different model (4264e795)
* Merge pull request #228 from yuriykorchmar/main (a0b4b739)
* translate dashboard to russian (4a36801b)
* k70 rgb rapidfire, k57 slipstream, bluetooth profiles (31d609a3)

## 2025-10-05

* backup and restore (cee9c845)

## 2025-10-03

* k57 rgb wireless (usb mode) (71eedc98)

## 2025-10-02

* leftovers (785488b2)
* Fn instead of Win key (71586361)
* k68 rgb (5dd93958)
* Merge pull request #225 from mayconht/main (482e0afe)

## 2025-10-01

* feat: adding ptbr language (40ecaefe)

## 2025-09-29

* k70 keyboard changes (e73b6fc4)

## 2025-09-27

* k70 mk2 key assignments, macro, performance, de layout (11a50a3a)
* k70 lux (67c141b0)

## 2025-09-26

* Merge pull request #221 from Inventums/add-swedish-k95-platinum (52e765fe)

## 2025-09-24

* Added Swedish layout for K95 Platinum (99649aa7)

## 2025-09-22

* docs update (cdc13581)
* virtuoso se (90de2cd9)

## 2025-09-21

* cleanup (c7ca85a7)

## 2025-09-20

* cleanup, speed profile reset on deletion (38a36c9f)
* cleanup (91974f3d)
* leftovers (92bcd853)

## 2025-09-19

* leftovers (17cda1b3)
* docs update (bb490292)
* commander duo (LINK mode) (53d2bc35)
* commander duo (12ffae3a)

## 2025-09-17

* m65 rgb elite (2d6df486)

## 2025-09-15

* docs update (3967f3a5)
* k95 platinum xt, k65plus dongle changes (9aa117a5)

## 2025-09-14

* temperature sensor info (cb5d4d45)
* make this struct (a789b072)
* Merge pull request #216 from Niram7777/ccxt-pump (9240d20a)
* Fix missing device in temperature profile (0e241696)
* CCXT Simpler label analyze (e24653c7)
* Liquid Temperature is not global (42e6e338)
* CCXT pump based on label (92e4c89b)
* cleanup (dd185338)
* cleanup (61c917e6)

## 2025-09-13

* dont validate 0 rpm profile (367b5a25)
* cleanup (50e4b629)
* fixups (e9ceb057)
* fixup (54eadeec)
* allow 0 as fan speed (a4cda7f3)
* k70 max UK, docs update (24e9eccd)

## 2025-09-11

* sabre pro champion series (cd00e46b)

## 2025-09-10

* cleanup (9aa3a6d0)
* fixups, support for iCUE 5000T RGB (a2e5bd2a)

## 2025-09-07

* more cleanup, memory fixup (1153382e)
* devices.go cleanup (36af5405)
* devices.go cleanup (2843c4e5)
* devices.go cleanup (6b8de01d)
* devices.go cleanup (b53c07a7)
* devices.go cleanup (5940d356)
* devices.go cleanup (63641522)

## 2025-09-06

* new devices, features, fixes (dc680c1f)

## 2025-09-03

* Merge pull request #207 from makk50/k95-es (3d5203a1)

## 2025-09-02

* Update k95platinum-es.json translated key descriptions (8db4b832)
* Update k95platinum-es.json (512bbfce)
* revert parts of watercolor change (1a3a5749)

## 2025-09-01

* lt100 cluster integration (4b035c57)
* gif animation resize (384efa83)

## 2025-08-31

* use pid for devices without serial (3279cb91)
* cleanup (d8d6b70c)
* cleanup (8ef9fa78)
* k100air key assignments, macro, performance (d22a295d)

## 2025-08-30

* cluster brightness, icons (c9735e89)

## 2025-08-29

* mm700,800, lt100, k100air cluster integration, commander pro 10 led strip (879467e8)

## 2025-08-28

* auto segments for qx and lx fans (a35832e0)
* cc, ccxt cluster integration (c1ce0851)

## 2025-08-26

* support for scimitar rgb, commander pro auto port detected (07611453)

## 2025-08-25

* ui img (5a979e8a)
* marquee, nebula, rotarystack, sequential, visor (da7e1223)
* rgb cluster (28055741)

## 2025-08-22

* zone is matrix without lcd (9ff3017b)
* more of memory (df7e14b9)

## 2025-08-21

* memory kits (8c8d1d54)
* Merge pull request #196 from PabloGS/main (84c19d89)

## 2025-08-20

* BufferSize fixes for k100airW.go (7b70826b)

## 2025-08-19

* k100 air slipstream rgb configuration (8f9cf253)
* Merge pull request #193 from makk50/k95-platinum-es (5b28b951)
* Update k95platinum-es.json reverted unique key id (b70d76a6)
* Update k95platinum-es.json (efad2976)
* k95 ES: fix non-exec mode, unique key id, and Z key mapping (ff59c2ca)
* add ES layout for k95platinum (26acb449)
* Merge pull request #192 from PabloGS/main (536a6027)

## 2025-08-18

* Update k95platinum-de.json (8a6b93c0)
* Update k95platinum-de.json (1157406a)
* fixups (4b3addf2)
* k95 platinum DE layout, fixups (3908f17d)
* fixups (2c1a477c)

## 2025-08-16

* close channels (221e66dc)
* commander core xt integration (171e72ef)

## 2025-08-14

* scimitar pro rgb (96a76bd2)
* commander core integration, pump matrix maps (d47fe1f4)

## 2025-08-13

* readme update (2f8786c9)
* memory integration (2815140b)
* hydro series (5f314485)
* elite, platinum integration (2779fb47)

## 2025-08-11

* dynamic color mode per controller (815b3c00)

## 2025-08-10

* regenerate lcd data when deviceId changes (dea932fe)
* global temperature profiles (d0ef8214)
* navigation auto-size (8728c7f7)
* Merge pull request #183 from ElessHorus/Add_translation_on_Keyboard_Layout (f8855fd8)
* Merge pull request #184 from ElessHorus/french_translation (ab5c0c34)
* Merge pull request #185 from ElessHorus/Add_french_layout_for_k100_air (ff96dd51)
* Add french layout for K100 Air (02eca26c)
* Add french language for translation (6b93c249)
* Add Keyboard Layout possible translation (21d12732)
* openrgb server (711d40b8)
* Merge pull request #182 from Niram7777/check-once-exe-silent-log (b2a33c43)
* Add silent log level for no output (1f5657ee)
* Check at Init if amd-smi is missing (to not spam later) (44c1c7d1)

## 2025-08-09

* Merge pull request #181 from Niram7777/refactor-m75w (ff66175c)

## 2025-08-08

* RGB mode m75W+U refactor (7641f254)
* cleanup (e7e65ca6)
* Merge pull request #178 from Niram7777/m75-wireless-model-rgp0158 (841a4588)
* Fix wrong endpoint, useless listenener (c0c13559)
* rgb override and rgb per led for platinum devices (da1657a0)
* rgb override and rgb per led for elite devices (32b71061)
* Add M75 WIRELESS (:2b08) (05db262d)
* rename this too (f325b78e)
* features, fixes (fe13405f)

## 2025-08-07

* Merge pull request #177 from Niram7777/fix-no-temp-nvidia-off (86b4b6db)
* Fix GPU temperature not updated (93f8ab48)
* Only call nvidia utilization if on (40430d3e)

## 2025-08-06

* Merge pull request #176 from Niram7777/fix-m65-ultra-wireless (ea0a1bc7)
* Fix M65 RGB ULTRA WIRELESS 1bd6 (EU) (bfeea228)
* Merge pull request #174 from Niram7777/nvidia-vfio-igpu (6ae398f4)
* Fix iGPU model empty (57c5ff02)
* Optional Nvidia monitoring (61ee2db0)
* Update FUNDING.yml (bd096375)

## 2025-08-03

* additional versions of link adapter (7f2bfb83)

## 2025-08-02

* remove donation part (5bf74eed)
* Create FUNDING.yml (2846dea3)
* readme update (2a58123e)
* memory update (e5d89c44)
* config changes (916121a6)
* 2b11 version of k65 plus wireless (aedf7704)
* prevent slipstream init if usb protocol is active (6c58410d)

## 2025-08-01

* crashfix (17a1af5f)
* new devices, features, fixes (57b043bd)

## 2025-07-28

* device init fixups (cc750d95)
* move lsh metadata out of code (c2d146e7)

## 2025-07-27

* fixup (72260748)

## 2025-07-26

* supported devices update (ad27e709)

## 2025-07-25

* new devices, features, fixes (825283bd)

## 2025-07-09

* fixup (b51ff88e)

## 2025-07-06

* ccxt external 3pin hub changes (a6b09758)
* fixups (d42fdbf7)

## 2025-07-05

* log to file, comments (9f1a978b)
* Merge pull request #149 from PabloGS/main (19e40d81)
* Added logic to get SKU from EEPROM (4280b1a9)
* Get SKU from EEPROM (218f6c3f)
* save DeviceOrder when saving dashboard settings (33707242)
* temperature source from external binary (0cb81f0e)
* fixups (4a67f628)

## 2025-07-04

* new fixes, features, ui changes (ba8a1e29)

## 2025-07-01

* Merge pull request #146 from IMidULti/systemd-auto-restart (e9336d8d)

## 2025-06-30

* Update OpenLinkHub.service (3ebc899c)
* Update OpenLinkHub.service with auto restart (d6a3ab4f)
* lock rgb map on update (aac84226)
* dont reset rgb on performance lock (f0a4347a)
* k60 rgb pro (b879a8ee)
* sniper dpi mode (96dbf05e)

## 2025-06-29

* readme update (e95c0fb0)
* readme update (381a5402)

## 2025-06-28

* systray backend (9c710284)
* fixup (2111fe6c)
* Circle and CircleShift optimization (059bfcb8)

## 2025-06-26

* new devices, features, fixes (1bda644a)

## 2025-06-15

* sensor text values (12cdffcf)
* lcd animations, fixes (c81e2c42)

## 2025-06-12

* Merge pull request #137 from josw123/main (ff112cc5)
* feat: add support for Corsair HX1200i (2025 version) (66f740f9)

## 2025-06-11

* https://github.com/jurkovic-nikola/OpenLinkHub/pull/135 for darkstar and nightsabre (a40dbeef)
* temperature rgb fixup - https://github.com/jurkovic-nikola/OpenLinkHub/issues/136 (7f5c8fca)

## 2025-06-10

* lets scale https://github.com/jurkovic-nikola/OpenLinkHub/pull/135 to all scimitars (f31654ca)
* Merge pull request #135 from Connicpu/scimitar-multibutton-hold (e76da58b)
* Use continue not return (39a6ba6c)

## 2025-06-09

* Update scimitar.go (d598c020)
* feat(scimitar): support press-and-hold for all buttons and multi-button pressing (5e1bf2de)
* leftovers (46992fb1)
* bulk: - k55 pro xt key assignments, performance mode - experimental mouse press and hold for scimitar (1be3) - fixups in template translations (c2d8fc12)

## 2025-06-08

* enter default action for labels (dfd7049f)
* corrections to k100air data (65368cb3)
* Merge pull request #132 from PabloGS/main (4245f082)
* Update k100airW.go (e25e67eb)
* Update k100air.json (a6e67577)
* Update k100air-de.json (2648e0de)
* Update keyboards.go (a3a0000a)
* Merge pull request #131 from PabloGS/main (161c9a0e)
* k55 pro key assignments, performance mode (725e5cea)
* Update README.md (5ebe05fd)

## 2025-06-07

* leftovers (430f382f)
* readme update (7f04145e)
* version bump (dcf210e4)
* k55 core key assignments, performance mode (ef583638)
* docker info update (f40606dc)
* leftovers (055da9b5)
* validate key colors (17e57bc2)
* fixup (6e2b6942)

## 2025-06-06

* read memory temp via hwmon (03b99e80)

## 2025-06-05

* new devices, features, fixes (c76461f5)

## 2025-05-28

* 9 triangles (7876477d)
* icons (acd23d21)
* lc100 accent triangle (5c2fc51c)

## 2025-05-23

* new devices, features, fixes (5566d1c7)

## 2025-05-21

* dont spam logs if rgb mode is not available (bd34caa2)

## 2025-05-20

* mouse key assignments per user profile (f233f98a)

## 2025-05-19

* Merge pull request #119 from gobblescoque/add-numpad-keybinds (bbf21e3e)

## 2025-05-18

* Fix input key codes for keyKpDivide and keyKpEnter (f4064c42)

## 2025-05-19

* Merge pull request #120 from LJspice/PWA (d6d8ffe5)

## 2025-05-18

* Update README.md (c1bc72d5)
* Add PWA icons with 192px and 512px for Chromium. Made from static/img/icons/icon-device.svg (c27a807c)
* Add initial PWA manifest and link it in header. Ref: https://developer.mozilla.org/en-US/docs/Web/Progressive_web_apps/Guides/Making_PWAs_installable (020c1580)
* Add numpad keybinds (8838ac99)
* image update (8538c6ab)
* delay key release (833178e2)

## 2025-05-17

* remove those on dirty stop (b4369c02)
* debug leftovers (e545bb3e)
* documentation update (60f058ed)

## 2025-05-16

* log fixup (e897c509)
* dependency cleanup (8aa4e2af)

## 2025-05-15

* new devices, fixes, features (1e3b150c)

## 2025-05-04

* Merge pull request #114 from LJspice/patch-1 (b8dc85e5)

## 2025-05-03

* Update README.md (15c9a203)
* Update README.md (181d9df9)

## 2025-05-02

* more work on led backend (c3b4f28f)

## 2025-05-01

* permission update (1fe813c5)
* readme update (445d4d1e)
* m65 rgb ultra wireless (usb, wireless) (e161927b)

## 2025-04-30

* k55 pro brightness stages (c8a228a8)
* support for k55 pro (43e59c83)
* support for hs80 max wireless (39c4ab96)

## 2025-04-28

* auto generate lcd modes, custom tempX_input option (1a83d140)

## 2025-04-27

* check perm flag (90a5b5d7)

## 2025-04-26

* readme update (62b8d435)
* hydro x device amount (1b06c7f5)
* commander core xt hydro x series (818797c0)
* support for hs80 rgb wireless (b5a27b71)

## 2025-04-24

* build workflow (e63be7e6)
* bulk: - go 1.23.8 - lcd updates - mouse updates - mm700 device ids - support for scimitar elite wireless se - initial mouse macro support - amd-smi manual path - typos and ui changes - initial backend support for per-led rgb (3501a456)

## 2025-04-12

* memory temperature profiles link system hub, commander core, commander core xt, commander pro (41c05226)

## 2025-04-09

* bulk: - low level usb implementation for legacy corsair aios - support for h150i platinum - support for h115i platinum - support for h100i platinum (98715a69)

## 2025-04-06

* check cpu / gpu model (af17842a)
* readme update (e330768b)
* icue nexus (de902a2b)

## 2025-03-25

* template updates (27fce742)

## 2025-03-23

* support for virtuoso max wireless (fef30753)

## 2025-03-21

* replace rocm-smi with amd-smi (01c47efb)
* missing stuff, error logging (fab906c3)
* k100 air multiple bluetooth profiles (cd70cf2c)
* bulk: - temperature offset for AMD Threadripper - k100 air slipstream / bluetooth mode switch - typos in templates - i2c logging - k70 pro rgb (fe42899c)

## 2025-03-06

* Merge pull request #86 from zomgugoff/patch-1 (53d8f29a)

## 2025-03-05

* Update README.md (89f649b0)

## 2025-03-02

* Merge pull request #79 from cnschu/k100-de-1 (cae9e31d)
* num4 position fix (8e938fb8)
* key labels fixed, main enter bigger (9c2047d7)

## 2025-03-01

* readme update for DDR4 kernel module (3b11f816)

## 2025-02-26

* link system hub fixup (63940302)

## 2025-02-23

* more cleanup (7bbb3942)
* cleanup, respect keyboard layout upon upgrade (d2daa341)
* template cleanup (472c01b9)
* SP fan description (def032d3)
* k100 air fixups, cleanup (4e4af116)

## 2025-02-20

* virtuoso battery indicator, missing DE keys for K100 (e2f9b1a7)

## 2025-02-19

* support for DDR4/DDR5 Light Enhancement Kits (505a8be0)

## 2025-02-17

* battery indicator for wireless devices (a2fffae8)

## 2025-02-16

* k70 rgb tkl polling rates, k65 plus wireless battery level (bd02503c)
* k70 rgb tkl champion series (a527331d)

## 2025-02-15

* Merge pull request #72 from PabloGS/main (a5b21bd3)
* German Layout for K100 Air RGB (wired/wireless) (0cc1a52f)
* k100 air changes (23849c50)
* k100 air changes (c26c0d30)
* harpoon rgb pro, wireless button response optimization, angle snapping, key assignments (717094e8)

## 2025-02-13

* dark core rgb pro se button response optimization, angle snapping, key assignments (359fee50)
* dark core rgb pro button response optimization, angle snapping, key assignments (429bba12)
* ironclaw rgb wireless button response optimization, angle snapping, key assignments (ee15b875)

## 2025-02-11

* readme (b1c6992c)
* katar pro wireless button response optimization, key assignments (de2c00fb)
* darkstar wireless button response optimization, angle snapping, key assignments (fa02eb12)
* nightsabre wireless button response optimization, angle snapping, key assignments (4876c294)
* m65 rgb ultra button response optimization, angle snapping, key assignments (71f4565d)
* m75 wireless button response optimization, angle snapping, key assignments (c7b9eb82)

## 2025-02-10

* m55, scimitar wireless button response optimization, angle snapping, key assignments (6fb48fc0)

## 2025-02-08

* m75 button response optimization, angle snapping, key assignments (d8193b11)
* ironclaw angle snapping, key assignments (12a5f104)
* scimitar angle snapping, key assignments (17536ca8)
* m55 rgb pro key assignments (47b5f9e4)

## 2025-02-05

* katar pro button response optimization, key assignments (0bbf7665)

## 2025-02-03

* build workflow (92c35852)
* M55 key assignments (3d8ff6f5)

## 2025-01-27

* lcd cleanup (dd23967d)

## 2025-01-25

* bulk: - config inits for logger changes - lcd font fixup - m55 implementation of angle snapping and button response optimization toggles - more work on key definitions and input manager (c788686b)
* Merge pull request #64 from keis/logger-config (8b2ecece)
* Add configuration for logger (10c4913e)

## 2025-01-21

* bulk: - support for k70 core tkl - support for k70 core tkl wireless (usb, wireless) - support for k70 pro tkl - keyboard, mouse UI changes - support for USB polling rate for USB mouse and keyboard (3f21efe1)

## 2025-01-16

* support for k70 mk2, darkstar (usb, wireless) (439b6ca3)

## 2025-01-12

* support for katar pro xt (7108bb54)
* mute indicator for virtuoso xt, simplified install for immutable distros (b37e6f45)

## 2025-01-10

* bulk: - harpoon rgb wireless (usb, wireless) - m65 rgb ultra - harpoon rgb pro - virtuoso rgb wireless xt (usb, wireless) (f063b322)

## 2025-01-08

* m75, m75 air wireless (usb, wireless) (a96044ef)
* dark core rgb pro (usb, wireless) (358aab27)

## 2025-01-07

* bulk: - rgb editor - support for dark core rgb pro se (usb, wireless) (234a6dd9)

## 2025-01-04

* lighting node core hardware lights (4937d665)
* lighting node pro hardware lights (3269f079)

## 2025-01-03

* additional change (4f9ad3b7)
* fixup for k70pro and lighting node pro (adfab59f)

## 2025-01-02

* fixups, sleep/resume, brightness changes, slipstream changes (48c4ae47)

## 2024-12-17

* bulk: - support for LCD images and animations - fixup for lt100 and lighting node pro packet start point (ab158377)

## 2024-12-15

* template update (8e486776)

## 2024-12-14

* forgot this... (b5624d58)
* katar pro wireless (f22c5da7)
* bulk: - m55 - m55 wireless - m55 rgb pro (bc57d688)
* udev lock to application username (4edc6e28)

## 2024-12-13

* bulk: - scimitar rgb elite wireless (wireless) - scimitar side buttons (09bd841c)

## 2024-12-12

* scimitar rgb elite wireless (usb) (34e343a7)
* scimitar rgb elite (6179fa20)
* Merge branch 'main' of github.com:jurkovic-nikola/OpenLinkHub (8ba8f98b)
* bulk: - k100 - nightsabre - more work on slipstream - rotator rgb brightness issue - changes how position works for link system hub, you will need to re-position your devices in dashboard - more devices under brightness slider - readme update (6a19c20f)

## 2024-12-09

* Merge pull request #40 from ciphorg/main (5367f02a)
* removed unrequired after=multi-user. corrected support for resuming service after systemd-sleep (bf85a22c)

## 2024-12-08

* proper lcd rotations, xd5 lcd detection (445d4a27)

## 2024-12-07

* cpu+gpu profile for CC, CCXT, Commander Pro and Elite coolers (f3286833)
* bulk: - slipstream - support for ironclaw rgb wireless (usb, wireless) - implementation of brightness slider - fixup for XD5 speed and minimum pump speed in profiles - fixup for XC7 lcd - support for both cpu and gpu in temperature profile, higher temperature wins (c43f6c10)

## 2024-12-04

* psu enumeration issue without serial (d6cedff8)
* bulk: - support for h100i platinum - support for h115i platinum - support for h100i platinum se - support for hx750i - support for hx850i - support for rm850i - support for rm1000i - input manager for keyboard media keys - fixups for elite, platinum and XT aio for default hardware color and packet discard (21b752ab)

## 2024-12-01

* standard license in all device files (818618b1)
* bulk: - cleanup of device init code - cleanup of web templates - decouple rgb from single file to per device - minor fixups and typos (3e9a8d49)

## 2024-11-29

* handle psu errors (8ff0c20d)

## 2024-11-28

* manual memory definition (f1790c2a)
* bulk: - lt100 - mm700 - st100 - hx1000i - hx1200i - hx1500i - katar pro (57ad1ba1)

## 2024-11-18

* error messages (c068ea31)
* Merge pull request #27 from tparvu/get-AMD-GPU-model (55b8dc1e)

## 2024-11-16

* improve error handling (4df41057)
* add AMD models lookup (2c12b658)

## 2024-11-15

* memory debug (11245711)
* this need convert (54f0a874)

## 2024-11-14

* Merge pull request #25 from tparvu/fix-amd-gpu-utilization-lcd (75c754c7)
* fix: AMD utilization (4562864e)

## 2024-11-12

* k70 pro brightness button (b99feaa8)
* more work on dongle (2fd4620f)

## 2024-11-11

* rgb scheduler (420a04b1)

## 2024-11-10

* handle dongle reconnection (6b352df0)
* K100 AIR RGB (a1d3ce32)

## 2024-11-09

* only if 0xff (12f880fb)
* K65 PLUS (Wireless) (46e40662)

## 2024-11-08

* readme update (0f993db8)
* K65 PLUS (USB) (542a2828)

## 2024-11-05

* K70 RGB PRO (f65ad457)

## 2024-11-04

* support for dynamic keyboard layouts (43adea00)

## 2024-11-03

* meh (6f9dfe36)
* bulk: - commander core argb support - commander core xt argb support - xd5 link fixups - multi lcd support per link system hub - support for K55 core - support for K65 pro mini - support for K70 core - complete removal of vertical ui - decouple fan and rgb control for commander core - decouple fan and rgb control for commander core xt (a4798d25)

## 2024-10-27

* readme typo (b63b9d8b)
* DDR5 support (51b52ef9)

## 2024-10-26

* dont double append crc (33b5b5f5)
* support for fedora atomic desktops (3f562ba3)

## 2024-10-25

* control rgb without pwm signal on commander core (e6e71cde)
* install.sh update (af9fc0b0)
* commander core debug option (311f9355)

## 2024-10-24

* check number convert (40d5ada9)
* bulk: - support for iCUE H100i RGB PRO XT - support for iCUE H115i RGB PRO XT - support for iCUE H150i RGB PRO XT - support for VENGEANCE RGB PRO - support for VENGEANCE RGB PRO SL - support for VENGEANCE RGB RT - support for VENGEANCE RGB RS - support for DOMINATOR PLATINUM RGB - support for VENGEANCE LPX - support for DOMINATOR PLATINUM - support for iCUE LINK ADAPTER - support for iCUE LINK LS350 Aurora RGB - support for iCUE LINK LS430 Aurora RGB - fixup for iCUE Commander Core fan enumeration and speed profiles - multi LCD support - part 1/2 - support for global RGB mode (7c4d3e0f)

## 2024-10-08

* rgb: - wave - rotator (255ee2cb)

## 2024-10-07

* update ignore list (4bba7876)
* bulk: - dynamic dashboard.json upgrade - implementation of celsius to fahrenheit in Dashboard - rgb temperature modes for cpu, gpu and liquid temp (you can modify colors and min/max temperature in rgb.json file) (17ca6400)

## 2024-10-06

* images (1f7cb1b9)

## 2024-10-05

* missing commander pro in index (165cedd8)
* ui changes (51188c1a)

## 2024-09-30

* bulk: - link system hub profile fixup for positions - xc7 support for dbus monitor - typos (468601b2)

## 2024-09-29

* lcd: - Render all text via code - Single background image - CPU/GPU combo modes - Rotation options (5a0f0acc)

## 2024-09-28

* CORSAIR XC7 ELITE LCD CPU Water Block (35bbf391)

## 2024-09-22

* simple upgrade script (a3e24a9b)
* bulk: iCUE Link System Hub: - QX Fan temperature probe can be used in temperature profiles - Simple device re-order in WebUI iCUE Commander Core: iCUE Commander Core XT: Commander Pro: - Temperature Probe can be used in temperature profiles (94f4a4c5)

## 2024-09-15

* readme update (74a12958)

## 2024-09-14

* readme update (ee73269a)

## 2024-09-12

* optional dbus system state monitor (7d6fe72f)

## 2024-09-11

* link system hub device re-initialization (568853dc)
* logging (9197af1e)

## 2024-09-10

* link system hub firmware check (2a5f140b)

## 2024-09-09

* change how icue link system hub is monitored (1540a0f7)
* temperature probe flags (b2fc932c)
* crashfix (b5b53939)
* respect hidden flag in temperature profiles and WebUI (e21f290d)

## 2024-09-08

* readme (ad0187f2)
* bulk: - css cleanup - html cleanup - support for iCUE LINK RX RGB MAX (4b88737b)

## 2024-08-30

* images (f0f01a32)
* bulk: iCUE Link System Hub: - AIO temperature protection - Device power draw protection - Support for XG3 Hybrid GPU Cooler - Change how LCD pump cover is detected (9a47129f)

## 2024-08-24

* board info, support for LX120 fans (637f84ed)

## 2024-08-22

* bulk: - readme update - index page icons - Fixed issue when returning from sleep and fan speed (7e764869)

## 2024-08-21

* readme cleanup, typos (365b4dca)
* add cpu, gpu and storage metrics in output (d959259c)

## 2024-08-20

* bulk: - Added support for prometheus metrics - Added support for disk temperature profiles via hwmon - Temperature profiles should be reloaded upon save (54c1c5af)
* Merge pull request #11 from kondas/main (df373eda)
* Update usable AMD temperature modules in README.md (7f927299)
* Update Docker instructions in README.md (65f776e4)
* Update Dockerfile (d8666ffa)
* disable pump inner LEDs when LCD cap is on, readme cleanup (56aad95a)

## 2024-08-19

* ui example image (40862b12)
* readme update (7daa5cb4)
* bulk: iCUE Link System Hub: - Support for LCD Pump Covers - Implementation of basic LCD modes (CPU temp, GPU temp, Liquid Temp, Pump Speed, Combined Metrics) - Update your udev rules from README.md for LCD device permission - Fixed issue with the amount of LED channels when LCD pump cover is installed - Fixed issue with wrong packet definition for large RGB chunks iCUE Commander Core: iCUE Commander Core XT: - Fixed multiple issues with device enumeration and RGB channels - Fixed issue with invalid channelIds and labels - Fixed issue with invalid channelIds and speed profiles Commander Pro: - Fixed issue with device enumeration and physical ports Lighting Node Pro: Lighting Node Core: - Fixed issue with device enumeration and device labels General: - WebUI refactor to look more simple and elegant - New build system - Introduction of .deb and .rpm packages for ease of installation - Liquid temperature profile is now shipped by default - Documentation update - First RC version (cac60fe4)

## 2024-08-16

* Merge pull request #9 from kondas/main (d6a638ef)
* Update README.md with Docker instructions (9c11763b)
* Add Dockerfile (622f7e37)

## 2024-08-15

* null pointer crashfix on LCD (a13c258b)
* readme update (fac13e87)
* iCUE Commander Core: - Support for LCD Pump Covers - Implementation of basic LCD modes (CPU temp, GPU temp, Liquid Temp, Pump Speed, Combined Metrics) - Update your udev rules from README.md for LCD device permission (1b857173)

## 2024-08-13

* bulk: - device labels - commander pro fan detection - cosmetic UI changes (ad6d7cd5)

## 2024-08-11

* readme update (4c5b100d)
* this should be more then a 0 (173162fc)
* fixed multiple issues with Commander Core AIO detection and LEDs. Thanks @stillGP for testing (42fc916f)
* typo in temps (97d525e0)
* bulk: - support for liquid temperature in temperature profiles - minor fixes - app build info - minor web ui changes (039fcb2d)

## 2024-08-10

* typo (8bf1fe5e)
* - compact index page - remove rgb links (b3cbc217)

## 2024-08-08

* bulk: - iCUE LINK TITAN H100i - iCUE LINK TITAN H150i - iCUE LINK TITAN H115i - iCUE LINK TITAN H170i - Commander Pro (4x temp probes, 2x LED hubs) - Remove usage of lm-sensors - Get CPU temperature from hwmon - Crashfix for Commander Core XT and LED Hub with 34 LED channel devices, aka QL fans - If speed packet is not applied, retry - Changes in WebUI - Compacted device overview - Note: Update your config file if upgrading due to CPU package (64cad767)

## 2024-08-04

* readme update (32633cd0)
* bulk: - Add support for H100i Elite RGB White - Add support for H150i Elite RGB White - Change static rgb profile to light blue - Optional Link System Hub device re-init on startup - If fan does not reports temperature, dont display on UI - Name changes for Link System Hub devices (7379feb5)

## 2024-08-03

* bulk: - Lighting Node CORE - Lighting Node Pro (f047e4c3)

## 2024-07-24

* readme update (5d44435a)
* bulk: - iCUE H100i Elite RGB - iCUE H115i Elite RGB - iCUE H150i Elite RGB (e5fd62c3)

## 2024-07-21

* leftovers (8c0a9edf)
* readme update (f84ffc46)
* iCUE COMMANDER Core XT (99731fc5)

## 2024-07-15

* readme update (0baaf473)
* bulk: - iCUE COMMANDER Core	(0c32) - iCUE COMMANDER Core (0c1c) - if all devices are set to static rgb profile, color should be sent only once - readme update - api update (fd83e7e5)

## 2024-07-13

* bulk: - enable or disable WebUI - enable or disable automatic speed control - readme update - api update for 3rd party integrations (cec71892)

## 2024-07-09

* check if device has its own ID (23bbd513)
* readme update (10fd0b91)
* if device is not supported, append new position (c2fbf74d)
* service file update (833c797e)
* bugs/improvements: - json temperature profile loading - new device VRM Fan, QX Max Fan - updated installatio instructions (96b76891)

## 2024-06-30

* missing folders (24718a4d)
* missing ui image (7825f80b)
* bulk: - multi-hub support - cpu temperature profiles - gpu temperature profiles - rgb per device - static temperature profiles - WebUI and API changes - automatic profile generation - simplified configuration (ac3105fb)

## 2024-05-28

* crashfix (d1af4af3)
* UI: - add jquery - add auto-refresh of temp and speed values (798d87a9)

## 2024-05-27

* Merge branch 'main' of github.com:jurkovic-nikola/OpenLinkHub (670105aa)
* common rgb function (ef587bf6)
* Update issue templates (197144cb)
* Update issue templates (3636e475)
* remove iCUE name (f655f679)
* leftovers (e425aa5c)
* Merge branch 'main' of github.com:jurkovic-nikola/OpenICUELinkHub (fdcf7890)
* readme update (74472866)
* ui (5340ffd4)
* readme update (90047034)
* Bulk: - RGB changes - Configuration split into multiple files for future use - Basic Web UI for overview (ec20a6cf)

## 2024-05-25

* crashfix: - dont crash on wake up - close previous rgb calls on wake up prior to calling new ones - random typos (99b99fe4)
* readme update (41ccd31f)
* Experimental rgb mode: - heartbeat (8988eb56)

## 2024-05-24

* Experimental rgb modes: - colorwarp - spinner (488c1fe9)
* Devices and color: - Move supported device list to json - experimental flickering color - future optimizations for led channels (669b30b9)
* cleanup (0120d25d)

## 2024-05-23

* Experimental RGB modes: - circle - circleshift (a249b410)
* missing config values (2799e781)
* Experimental RGB modes: - colorshift - colorpulse (85213c87)

## 2024-05-22

* leftovers (4695db7b)
* Experimental RGB modes: - rainbow - watercolor (4c77b572)

## 2024-05-20

* Update README.md (d0eec62e)
* Update go.yml (9c63380c)
* Create go.yml (16a51d9e)

## 2024-05-17

* broken multichunk array (1772f1e4)

## 2024-05-12

* readme update (1ac9df84)

## 2024-05-11

* leftovers (032bd4e3)
* color api (3e3fe8f9)

## 2024-05-10

* operating mode in json output (790bc849)

## 2024-05-09

* remove hardcoded VID/PID and wrong paste... (fed08521)
* remove hardcoded VID/PID (ce8af8c3)
* readme update (85f711da)
* custom temperature curve colors (edd5c193)

## 2024-05-08

* initial service version (0cc8d335)
* Initial commit (96b5d735)
