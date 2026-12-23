# Auditoría real: 2Moons original vs port Second Genesis

Inventario obtenido directamente de `2Moons/` (no de `mapa.md`): 40 ficheros en `Show*Page` (39 páginas + index), 12 `MissionCase*`, 8 cronjobs y 43 tablas de `2Moons/install/install.sql`. Para el mapa completo de **todas** las funciones, clases, páginas admin/login y piezas reutilizables del original, ver `ORIGINAL_MAP.md`.

## Páginas del juego (`2Moons/includes/pages/game/`)

| Original | Estado en el port |
|---|---|
| ShowOverviewPage | **Reflejada** — pestaña Visión general, telemetría, colas, flotas, `/api/status` |
| ShowBuildingsPage | **Reflejada** — Edificios + `POST /api/planets/{id}/build` |
| ShowResearchPage | **Reflejada** — Investigación + `POST /api/planets/{id}/research` |
| ShowShipyardPage | **Reflejada** — Astillero + `POST /api/planets/{id}/shipyard` |
| ShowFleetStep1/2/3, ShowFleetTable, ShowFleetAjax | **Reflejadas** — pestaña Flota, 12 misiones (1–11 y 15), `/api/planets/{id}/fleets` |
| ShowPhalanxPage | **Reflejada** — `POST /api/planets/{id}/phalanx` |
| ShowInformationPage | **Reflejada** (jumpgate) — `POST /api/planets/{id}/jumpgate` |
| ShowAlliancePage | **Reflejada** — `/alliance`, rangos, permisos, chat |
| ShowRaportPage | **Reflejada** — Informes + `/api/reports` |
| ShowImperiumPage | **Reflejada** — Colonias y lunas |
| ShowGalaxyPage | **Reflejada** — Galaxia + `GET /api/galaxy/{g}/{s}` (15 posiciones) |
| ShowMessagesPage | **Reflejada** — Mensajes + `/api/messages` |
| ShowNotesPage | **Reflejada** — Notas + `/api/notes` |
| ShowStatisticsPage | **Reflejada** — Estadísticas + `/api/statistics` |
| ShowBattleSimulatorPage | **Reflejada** — Simulador + `/api/combat/simulate` |
| ShowSettingsPage | **Reflejada** — renombrar planeta, preferencias de cuenta (`/api/settings`), cambio de contraseña (`/api/settings/password`), modo vacaciones; configuración global en `/admin` |
| ShowOfficierPage | **Reflejada** — `/api/officiers` (compra con DM), 15 oficiales, bonos en economía/combate/tiempos, pestaña Oficiales |
| ShowResourcesPage | **Reflejada** — HUD en vivo con tasas y barras |
| ShowTechtreePage | **Reflejada** — `GET /api/techtree`, pestaña Árbol tecnológico; `vars_requriements` sincronizado al 100% (72 elementos, 184 requisitos) |
| ShowPlayerCardPage | **Reflejada** — `GET /api/players/{id}`, ficha desde búsqueda |
| ShowBanListPage | **Reflejada** — `GET /api/bans`, pestaña Baneos; sanción en `/api/admin/users/{id}/ban` |
| ShowFleetMissilePage | **Reflejada** — misión 10 MIP (503/502) con fórmula original `calculateMIPAttack` |
| ShowTraderPage, ShowFleetDealerPage | **Reflejadas** — `/api/planets/{id}/trader` y `/dealer` con tasas/comisión originales |
| ShowRecordsPage | **Reflejada** — `/api/records`, tabla `records`, pestaña Récords |
| ShowBoardPage | **Reflejada** — `GET /board` redirige a `forum_url` |
| ShowChatPage | **Reflejada** — `/api/chat` GET/POST, pestaña Chat global |
| ShowBuddyListPage | **Reflejada** — `/api/buddies` GET/POST/accept/delete, pestaña Amigos |
| ShowTicketPage | **Reflejada** — `/api/tickets` (listar, crear, detalle, responder, cerrar), pestaña Soporte |
| ShowQuestionsPage | **Reflejada** — `GET /api/questions`, pestaña Preguntas |
| ShowChangelogPage | **Reflejada** — `GET /api/changelog`, pestaña Cambios |
| ShowSearchPage | **Reflejada** — `GET /api/search` (jugadores, planetas, alianzas) |
| ShowLogoutPage, ShowErrorPage | **Reflejadas** — botón Salir y manejo de errores HTTP/UI |

## Misiones de flota (`2Moons/includes/classes/missions/`)

| Original | Estado |
|---|---|
| MissionCaseAttack | **Reflejada** — combate, botín, escombros, luna, `battle_hall` (`internal/combat`, `fleet_events.go`) |
| MissionCaseACS | **Reflejada** — misión 2 + `fleet_group`/`fleet_groups`/`fleet_group_members`, resolución combinada y borrado del grupo; entrada en `battle_hall` |
| MissionCaseTransport | **Reflejada** — misión 3 |
| MissionCaseStay, MissionCaseStayAlly | **Reflejadas** — misión 5 (propio o aliado) |
| MissionCaseSpy | **Reflejada** — misión 6, detección, informe (`internal/spy`) |
| MissionCaseColonisation | **Reflejada** — misión 7, posiciones por expedición (`internal/colonize`) |
| MissionCaseRecycling | **Reflejada** — misión 8, recoge escombros |
| MissionCaseDestruction | **Reflejada** — misión 9, estrellas de la muerte (`internal/moon`) |
| MissionCaseMIP | **Reflejada** — misión 10, fórmula original, interceptores 502, silo 4 |
| MissionCaseFoundDM | **Reflejada** — misión 11, nave 220, constantes originales (30/0.25/423–1278/50), informe `darkmatter` |
| MissionCaseExpedition | **Reflejada** — misión 15, 7 tipos de resultado (`internal/expedition`) |
| (propia del port) Deploy | **Añadida** — misión 4, naves permanentes a planeta/luna propios |

## Cronjobs (`2Moons/includes/classes/cronjob/`)

| Original | Estado |
|---|---|
| CleanerCronjob | **Reflejado** — `StartCleanerWorker` + `clean()` (cubierto por test) |
| DailyCronjob | **Reflejado** — `RunDailyCron`: +10 PC (tope 30), caducidad de vacaciones, `ANALYZE`; programado por `StartCronWorker` con `cron_runs` |
| InactiveMailCronjob | **Reflejado** — marca `inactive_mail` según `mail_active` y `del_user_sendmail` |
| ReferralCronjob | **Reflejado** — paga `ref_bonus` DM al referidor cuando el invitado alcanza `ref_minpoints`, mensaje incluido |
| StatisticCronjob | **Reflejado** — ranking calculado en vivo en `/api/statistics` + `ANALYZE` diario |
| DumpCronjob, TeamSpeakCronjob, TrackingCronjob | **No aplican** al stack actual (backup/TS3/analytics externos); sustituibles por herramientas de infraestructura |

## Tablas (`2Moons/install/install.sql`, 43 tablas)

**Arte original:** los **599 ficheros gráficos** de `2Moons/` (3,42 MB: 92 imágenes de elementos, 60 planetas + 59 miniaturas, recursos, emblemas de alianza, fondos `bkd_page.jpg`/`banner.jpg`, banderas, emoticones, etc.) están copiados en `frontend/static/original/` por `scripts/copy-original-art.mjs` y conectados a la UI (`elementImage`, `planetImage`, `planetThumbImage`, `resourceImage`, fondos y permisos de alianza).

**Reflejadas o equivalentes:** `users`, `planets`, `fleets`, `alliance`, `alliance_ranks`, `messages`, `notes`, `alliance_chat` (≈`chat_messages`), `events` (≈`fleet_event`), `reports` (≈`raports`), `server_config` (≈`config`), `pve_targets` (nueva), `fleet_groups`/`fleet_group_members` (≈`aks`, `users_to_acs`), `battle_hall` (≈`topkb`, `users_to_topkb`), `buddy` (≈`buddy`, `buddy_request`), `tickets`/`ticket_answers` (≈`ticket`, `ticket_answer`), `records`, `shortcuts`, `cron_runs` (≈`cronjobs_log`), `chat_bans`, `chat_invitations`, `chat_online`, `alliance_request` (y `ally_request`, `ally_request_notallow`, `ally_request_min_points`, `ally_max_members` en `alliances`).

**Portadas a código Go:** `vars`, `vars_rapidfire`, `vars_requriements` → `internal/construction`, `internal/combat`, `internal/fleet`, `internal/spy`, `internal/moon`.

**Sustituidas por la arquitectura moderna:** `session` → JWT; `banned` → `users.banned_at`; `news` → `server_config.news_text`; `cronjobs` → goroutines + `cron_runs`; `statpoints` → cálculo en vivo; `log`/`log_fleets` → `events` + logs; `lostpassword` → flujo de soporte/ajustes; `system` → `server_config`; `multi`/`users_valid`/`users_to_extauth` → no aplican (auth JWT propia); `diplo` → `alliance_diplomacy` y `/api/alliances/{id}/diplomacy` (6 tipos de pacto del original, aceptar/rechazar/romper, bloqueo de ataques entre alianzas con pacto pacífico).

- **Arte ilustrado derivado del original, look Second Genesis:** los 599 ficheros de `2Moons/` se conservan como referencia en `frontend/static/original/`; `scripts/transform-art.ps1` genera copias ilustradas optimizadas en `frontend/static/images/` (**92 elementos, 60 planetas + miniaturas, 5 recursos, fondos, menú y emblemas; 1,71 MB**) manteniendo las pinturas y siluetas originales, con gradación orbital, marco de categoría y compresión ajustada (sin vectores planos). Animación sutil por CSS (hover en unidades, flotación del planeta, `prefers-reduced-motion`). Navegación lateral vertical de 3 categorías y drawer móvil, verificada en navegador (31 entradas, 0 imágenes rotas, sin pestañas horizontales).
- **90 parámetros editables** en `/admin` (90/90 sembrados en `server_config` y conectados a lógica real, sin knobs muertos): colas (`max_elements_build/tech/ships`, `max_fleet_per_build`, `factor_university`, `silo_factor`), economía (`energy_basic_income`, recursos/campos iniciales, `planet_factor`), universo (`max_galaxy/system/planets`, `debris_moon`, `vmode_min_time`), combate (`fleet_cdr`, `defs_cdr` como factores de escombros), acceso (`game_disable`, `close_reason`, `noobprotection`, `adm_attack`, `alliance_create_min_points`), chat y limpieza (`chat_closed`, `chat_allowchan/mes/logmessage`, `message_delete_days`, `del_oldstuff`, `ref_max_referals`), SMTP y estadísticas (`smtp_*`, `stat_settings`, `stat`, `stat_level`) y **43 banderas `moduls`**. HUD compacto y botones deshabilitados con motivo exacto (requisitos, era, ubicación, campos, silo, cola y recursos).
- **Reglas del original portadas desde `ORIGINAL_MAP.md`**: íntegramente (campos, 43 módulos, novatos, MIP, huecos/silo, recuperación + SMTP, BBCode, 9 idiomas, stats, admin avanzado, emoticones/sonidos/banderas, **multiuniverso aislado `/u/{id}`** y **bonos por oficial/clave `FactorFor`/`FactorSum`**). Ver `ORIGINAL_MAP.md` §7.

## Del GDD nuevo (ROADMAP / Project Idea Inicial)

- **Puntos de Comando** — implementados: +10/día hasta 30 (cronjob), coste 2 PC por ataque/ACS PVP y 0,5 PC por espionaje PVP; PVE gratis.
- **Eras Galácticas** — implementadas: `era_enabled`, `era_start`, `era2_day`, `era3_day`, `era_mine_cap`, `era_global_points`; `GET /api/era`, badge en la interfaz, bloqueo de naves/defensas pesadas y tope de minas en Era 1; desbloqueo por día o puntos globales; las Ruinas Antiguas PVE (dificultad ≥21) se ocultan y bloquean hasta la Era 2.
- **Talentos de cuenta (nivel 20)** — implementados: Gremio Minero (+20% producción; activa +50% 2 h, recarga 24 h), Alto Mando (naves +15% velocidad de construcción; activa oculta flotas 4 h de la falange), Liga Mercante (teletransporte entre planetas propios con 5% comisión). Endpoints `/api/talents`, `/api/talents/faction`, `/api/talents/activate`, `/api/planets/{id}/teleport`.
- **Sector Cero / victoria de temporada** — implementado en `sector_zero`: se desbloquea en Era 3, alianzas donan recursos para la Antena Hiperespacial, fase de asedio de 5 días con ataques de otras alianzas (poder de flotas/defensas), victoria con medalla persistente en `users.medals` y reinicio tras 7 días. Endpoints `/api/sector-zero`, `/api/sector-zero/donate`, `/api/sector-zero/attack`; transición también en cron diario.
- **Cuenta Commander** — implementada: +5 huecos de cola, renovable con materia oscura, sin ventajas de combate (`/api/commander`).
- **Cosméticos** — implementados: skins de planeta comprables con materia oscura (`/api/cosmetics`, `users.cosmetic_skin`).
- **PWA y Web Push VAPID** — implementados: `manifest.webmanifest`, `service-worker.js` (caché offline, `notificationclick`, handler `push`), alta/baja/listado de suscripciones en `push_subscriptions` (`/api/push/subscriptions`), clave pública en `/api/push/vapid`, envío de prueba en `/api/push/test` y disparo automático VAPID (JWT ES256 + cifrado RFC 8188 `aes128gcm`, `internal/push`) al recibir `incoming_attack`, funcionando incluso con la pestaña cerrada. Configuración `VAPID_PRIVATE_KEY` / `VAPID_SUBJECT` en `.env`.
- **Cronjobs del original** — Daily, InactiveMail, Referral y Statistic operativos.

**Nota:** los requisitos de elementos 600+ se siguen ignorando en `checkRequirements` porque los talentos de facción son de cuenta, no de tecnología.

## Verificación de superficie

- `internal/server/http_integration_test.go` (`-tags=integration`) ejercita **todos los endpoints HTTP** (`/api/auth/*`, `/api/status`, `/api/galaxy`, `/api/me`, `/api/planets/*`, `/api/messages/*`, `/api/notes`, `/api/officiers`, `/api/talents*`, `/api/commander`, `/api/cosmetics`, `/api/sector-zero*`, `/api/statistics`, `/api/combat/simulate`, `/api/reports`, `/api/pve/targets`, `/api/alliances/*`, `/api/chat`, `/api/buddies*`, `/api/tickets*`, `/api/records`, `/api/shortcuts`, `/api/search`, `/api/players/{id}`, `/api/settings*`, `/api/planets/{id}/trader`, `/api/planets/{id}/dealer`, `/api/techtree`, `/api/battlehall`, `/api/bans`, `/api/questions`, `/api/changelog`, `/api/acs`, `/api/push/vapid`, `/api/push/subscriptions`, `/api/push/test`, `/board`, `/api/admin/*`) y el handshake real del WebSocket contra PostgreSQL, incluida la alerta `incoming_attack` y el disparo VAPID cifrado.
- `internal/game/integration_test.go` (`-tags=integration`) cubre el ciclo completo de eventos (construcción, investigación, astillero, transporte, espionaje, ataque, reciclaje, colonización, TimeChange, dead-letter, cleaner, Stay, MIP, ACS + Battle Hall, FoundDM y cronjob diario con referidos e inactivos).
- `node scripts/sync-gamedata.mjs` mantiene `Requirements` sincronizado con `vars_requriements` del original: **72 elementos / 184 requisitos, 0 diferencias**.
- Migraciones `001`–`021` aplicadas sobre un esquema antiguo producen **284 columnas y 65 índices idénticos** a `schema.sql` (incluidos `cron_runs`, `sector_zero`, `users.medals`, `alliance_diplomacy`, `chat_bans`, `chat_invitations`, `chat_online`, `alliance_request`, `push_subscriptions`, `password_resets` y `universes`).
- `/api/alliances/{id}/diplomacy` añadido a la superficie HTTP verificada.
