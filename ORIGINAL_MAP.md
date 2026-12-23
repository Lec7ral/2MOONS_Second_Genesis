# Mapa del repositorio original `2Moons/` (v1.8.git)

Inventario real del original para decisiones futuras del port **2MOONS: Second Genesis**.
Estado del port: **completo a nivel de superficie jugable** (páginas, 12 misiones, cronjobs aplicables, 43 tablas, GDD), con arte ilustrado derivado del original. Este mapa señala **qué hay en el original, qué función cumple cada módulo y qué piezas siguen siendo útiles para el futuro**.

**Volumen:** 229 ficheros PHP, 43 tablas (`install/install.sql`), 10 idiomas (`language/`), 599 imágenes (`styles/`, `chat/img/`), plantillas Smarty (`styles/templates/`), JS (`scripts/`).

---

## 1. Páginas de juego (`includes/pages/game/`, 40 ficheros)

| Original | Función | Equivalente en el port | Valor futuro |
|---|---|---|---|
| `AbstractGamePage.class.php` | Base común de páginas, permisos, sesión y plantillas | `auth.AuthMiddleware`, handlers `game/*` | Patrón de seguridad de página |
| `ShowOverviewPage` | Visión general: noticias, planetas, colas, flotas, eventos | pestaña *Visión general* + `GET /api/planets` | `OverviewNewsFrame` ya configurable |
| `ShowBuildingsPage` / `ShowResearchPage` / `ShowShipyardPage` | Colas de edificios, tecnologías y unidades con `class.BuildFunctions` | `BuildHandler`, `ResearchHandler`, `ShipyardHandler`, `ModuleList.svelte` | `getMaxConstructibleElements` / `getRestPrice` (ver §7) |
| `ShowFleetStep1/2/3`, `ShowFleetTable`, `ShowFleetAjax` | Flujo de envío de flota en 3 pasos, tabla de flotas en vuelo y AJAX de destinos | `SendFleetHandler`, `FleetsHandler`, pestaña *Flota* | `GetAvailableMissions`, `GetFleetMaxSpeed` ya en `internal/fleet` |
| `ShowFleetMissilePage` | Lanzamiento de misiles interplanetarios (MIP) | misión 10 + `resolveMIP` (`fleet_events.go`) | `calculateMIPAttack` ports |
| `ShowGalaxyPage` | Mapa 9×400×15, escombros, lunas, acciones por posición | `GalaxyHandler`, pestaña *Galaxia* | `class.GalaxyRows` (`inMissileRange`, `getAllowedMissions`) |
| `ShowPhalanxPage` / `ShowInformationPage` | Falange lunar y puerta de salto | `PhalanxHandler`, `JumpGateHandler` | Completo |
| `ShowImperiumPage` / `ShowResourcesPage` | Imperium (planetas/lunas) y tasas de producción | pestaña *Colonias y PVE*, `ResourceHud` | Completo |
| `ShowOfficierPage` | Contratación de oficiales 601–615 y bonos | `OfficiersHandler` + pestaña *Oficiales* | `getFactors()` por elemento (ver §7) |
| `ShowTechtreePage` | Árbol de requisitos desde `vars_requriements` | `/api/techtree` + pestaña | Sincronizado 72/184 |
| `ShowTraderPage` / `ShowFleetDealerPage` | Comercio de recursos y venta de naves | `TraderHandler`, `FleetDealerHandler` | Completo |
| `ShowAlliancePage` | Alianzas, rangos, permisos, chat, **diplomacia**, **solicitudes** | `/alliance`, `/api/alliances/*`, `alliance_diplomacy`, `alliance_request` | Completo (incl. GDD) |
| `ShowRaportPage` / `ShowBattleHallPage` / `ShowBattleSimulatorPage` | Informes, salón de batalla, simulador | `/api/reports`, `/api/battlehall`, `/api/combat/simulate` | `GenerateReport` / `calculateSteal` como referencia de formato |
| `ShowStatisticsPage` / `ShowRecordsPage` / `ShowPlayerCardPage` | Rankings, récords, ficha de jugador | `/api/statistics`, `/api/records`, `/api/players/{id}` | `class.statbuilder` (`stat_settings`, `stat_level`) |
| `ShowMessagesPage` / `ShowNotesPage` / `ShowBuddyListPage` / `ShowChatPage` | Mensajes, notas, amigos, chat | `community.go`, `social.go`, `chat_features.go` | `BBCode::parse` para formato en mensajes (ver §7) |
| `ShowTicketPage` | Sistema de soporte con categorías y respuestas | `/api/tickets*` | `class.SupportTickets::getCategoryList` |
| `ShowSettingsPage` | Renombrar planeta, preferencias, modo vacaciones, password | `/api/settings*` | Completo |
| `ShowSearchPage` / `ShowBanListPage` / `ShowQuestionsPage` / `ShowChangelogPage` / `ShowBoardPage` | Búsqueda, baneos, FAQ, cambios, foro | `/api/search`, `/api/bans`, `/api/questions`, `/api/changelog`, `/board` | Completo |
| `ShowLogoutPage` / `ShowErrorPage` | Cierre de sesión y errores | botón *Salir*, manejo HTTP/UI | Completo |

---

## 2. Misiones de flota (`includes/classes/missions/`, 12 + 4 funciones)

| Misiones del original | Función | Port |
|---|---|---|
| `MissionCaseAttack` | Combate PVP, botín, escombros, luna | `resolveAttack` (`fleet_events.go`), `internal/combat` |
| `MissionCaseACS` | Ataque combinado por grupo (`aks`, `users_to_acs`) | misión 2 + `fleet_groups`, `fleet_group_members` |
| `MissionCaseTransport` / `MissionCaseStay` / `MissionCaseStayAlly` | Transporte y estacionamiento propio/aliado | misiones 3 y 5 |
| `MissionCaseSpy` | Espionaje, detección e informe | misión 6, `internal/spy` |
| `MissionCaseColonisation` | Colonización según tecnología | misión 7, `internal/colonize` |
| `MissionCaseRecycling` | Recogida de escombros | misión 8, `resolveRecycle` |
| `MissionCaseDestruction` | Destrucción de luna con estrellas de la muerte | misión 9, `internal/moon` |
| `MissionCaseMIP` | Misil interplanetario | misión 10, `calculateMIPAttack` |
| `MissionCaseFoundDM` | Buscador de materia oscura | misión 11 (constantes originales) |
| `MissionCaseExpedition` | 7 resultados de expedición | misión 15, `internal/expedition` |
| *(misión propia del port)* Deploy | Despliegue permanente a planeta/luna propio | misión 4 |
| **Funciones auxiliares** | `calculateAttack.php`, `calculateMIPAttack.php`, `calculateSteal.php`, `GenerateReport.php` | `internal/combat`, `internal/spy`, informes (`reports`) |

---

## 3. Cronjobs (`includes/classes/cronjob/`, 9 ficheros)

| Original | Función | Port |
|---|---|---|
| `CleanerCronjob` | Limpieza de eventos, flotas y mensajes antiguos | `clean()` (`community.go`), `del_oldstuff`, `message_delete_days` |
| `DailyCronjob` | +10 PC, caducidad de vacaciones, mantenimiento | `RunDailyCron` (`cron.go`), `cron_runs` |
| `InactiveMailCronjob` / `ReferralCronjob` | Aviso de inactividad / pago de referidos | `cron.go` (`mail_active`, `ref_*`, `ref_max_referals`) |
| `StatisticCronjob` | Recálculo de rankings y récords | cálculo en vivo `/api/statistics` + `ANALYZE` diario |
| `DumpCronjob` | Backup SQL (`SQLDumper.class.php`) | **No aplica** (infraestructura) |
| `TeamSpeakCronjob` | Sincronización con TS3 | **No aplica** (infraestructura) |
| `TrackingCronjob` | Analítica externa | **No aplica** (infraestructura) |

---

## 4. Clases core de lógica (`includes/classes/` y `includes/`)

| Fichero | Funciones / responsabilidad clave | Estado para el futuro |
|---|---|---|
| `GeneralFunctions.php` | `getFactors` (bonos por oficiales), `CheckNoobProtec`, `CalculateMaxPlanetFields`, `isModuleAvailable`, `isVacationMode`, `pretty_time`, `message`, `getPlanets` | **Útil:** `getFactors`, `CheckNoobProtec` exacto, `CalculateMaxPlanetFields`, `moduls` |
| `class.BuildFunctions.php` | `getBuildingTime`, `getElementPrice`, `getMaxConstructibleElements`, `getMaxConstructibleRockets`, `isElementBuyable`, `isTechnologieAccessible`, `getRestPrice` | Tiempos/precios ports; **útil:** límite de construibles y cohetes por silo |
| `class.FleetFunctions.php` | `GetFleetMaxSpeed`, `GetFleetConsumption`, `GetMissionDuration`, `GetAvailableMissions`, `GetFleetRoom`, `sendFleet`, `getDMMissionLimit`, `getExpeditionLimit`, `GetMaxFleetSlots` | `internal/fleet` + `fleet_handler.go`; **útil:** `GetMaxFleetSlots`, `getDMMissionLimit` |
| `class.GalaxyRows.php` | `getGalaxyData`, `getAllowedMissions`, `inMissileRange`, `getDebrisData`, `getMoonData` | `GalaxyHandler`; **útil:** `inMissileRange` (MIP por distancia) |
| `class.PlanetRessUpdate.php` | `CalcResource`, `UpdateResource`, `BuildingQueue`, `ResearchQueue`, `ShipyardQueue` | `resources.go`, `events.go`, `build_queue.go` |
| `PlayerUtil.class.php` | `createPlayer`, `createPlanet`, `createMoon`, `deletePlayer`, `deletePlanet`, `allowPlanetPosition`, `maxPlanetCount`, `sendMessage` | `auth/register.go`, `colonize`, `moon` |
| `class.statbuilder.php` | `MakeStats`, `Get*Points`, `SetNewRanks`, `setRecords`, `CheckUniverseAccounts` | `/api/statistics`, `/api/records`; **útil:** `stat_settings`/`stat_level` |
| `Config.class.php` / `Universe.class.php` | Configuración por universo, `generateInstances`, `reload`, `save`; multiuniverso `add`, `current`, `getEmulated` | `config.Settings` (1 universo); **útil:** multiuniverso |
| `Database.class.php` / `Database_BC.class.php` | Capa de consultas (`select`, `insert`, `update`, `quote`), nombres de tablas | `pgxpool` + `schema.sql` |
| `Session.class.php` / `HTTP.class.php` / `HTTPRequest.class.php` | Sesión PHP, `_GP`, peticiones HTTP | JWT + middleware; `HTTPRequest` útil para integraciones |
| `Mail.class.php` / `BBCode.class.php` / `Language.class.php` | SMTP, formato BBCode, i18n (10 idiomas) | **Útil:** `BBCode::parse` y traducciones completas (`language/*/INGAME.php`) |
| `Cache.class.php` + `cache/builder/*` | `BannedBuildCache`, `LanguageBuildCache`, `TeamspeakBuildCache`, `VarsBuildCache` | caché en memoria/Redis; referencia de claves cacheables |
| `class.template.php` / `class.theme.php` / `class.Log.php` / `SQLDumper.class.php` / `class.SupportTickets.php` / `ArrayUtil.class.php` | Smarty, temas, logging, dumps, tickets, utilidades | *SupportTickets* reflejado; resto infraestructura PHP |
| `extauth/facebook.class.php`, `openid.class.php` | Login externo | **No aplica** al stack JWT propio |
| `includes/common.php`, `constants.php`, `dbtables.php`, `vars.php`, `FleetHandler.php`, `PlanetData.php`, `config.sample.php` | Bootstrap, constantes (`MODULE_*`, `AUTH_*`), 43 nombres de tablas, catálogo de variables, despacho de misiones | `gamedata.ts`, `construction.go`, `schema.sql` |

---

## 5. Panel de administración (`includes/pages/adm/`, 40 ficheros)

**Ya reflejado en `/admin`:** `ShowConfigBasicPage` y `ShowConfigUniPage` (78 parámetros conectados), `ShowOverviewPage` (estadísticas), `ShowAccountEditorPage`/`ShowBanPage` (lista y suspensión), `ShowConfigUniPage` (foro/comerciante/cronjobs).

**Disponible para ampliar más adelante:**

| Fichero | Función que aportaría |
|---|---|
| `ShowModulePage` | Activar/desactivar módulos del juego (`Config.moduls`, `isModuleAvailable`) |
| `ShowRightsPage` | Editor visual de permisos de rangos de alianza |
| `ShowGiveawayPage` | Reparto de recursos/DM a jugadores o alianzas |
| `ShowSendMessagesPage` | Mensaje masivo a todos los jugadores |
| `ShowAccountDataPage` / `ShowQuickEditorPage` / `ShowActivePage` / `ShowMultiIPPage` | Edición avanzada de cuentas, multisesión/IP, activity |
| `ShowFlyingFleetPage` | Inspección y gestión de flotas en vuelo |
| `ShowResetPage` / `ShowUniversePage` | Reinicio de temporada / gestión de universos |
| `ShowCronjobPage` / `ShowStatsPage` / `ShowStatUpdatePage` | Ejecución manual de cronjobs y recálculo de stats |
| `ShowLogPage` / `ShowMessageListPage` / `ShowNewsPage` | Logs, buzón global, noticias |
| `ShowChatConfigPage` / `ShowDisclamerPage` / `ShowSupportPage` | Config de chat, aviso legal, soporte |
| `ShowSearchPage` / `ShowAutoCompletePage` / `ShowCreatorPage` | Búsqueda y creación masiva de cuentas/planetas |
| `ShowClearCachePage` / `ShowDumpPage` / `ShowPassEncripterPage` / `ShowTeamspeakPage` / `ShowFacebookPage` / `ShowVertify` / `ShowMenuPage` / `ShowTopnavPage` / `ShowIndexPage` / `ShowLoginPage` / `ShowLogoutPage` / `ShowInformationPage` | Utilidades de infraestructura/UI del admin PHP |

---

## 6. Login / público (`includes/pages/login/`, 15 ficheros)

| Fichero | Función | Port |
|---|---|---|
| `ShowLoginPage`, `ShowRegisterPage`, `ShowLogoutPage`, `ShowErrorPage`, `AbstractLoginPage` | Autenticación y registro (con captcha `capaktiv`) | `/api/auth/*`, portada; captcha **pendiente opcional** |
| `ShowLostPasswordPage`, `ShowVertifyPage` | Recuperación de contraseña por email + token (`lostpassword`) | **Pendiente útil** (hoy se resuelve por soporte) |
| `ShowNewsPage`, `ShowRulesPage`, `ShowDisclamerPage`, `ShowBanListPage`, `ShowBoardPage`, `ShowBattleHallPage`, `ShowScreensPage`, `ShowExternalAuthPage` |noticias, reglas, legal, baneos, foro, salón, capturas, auth externo | parcial: noticias en `/api/status`, baneos/foro/salón sí; reglas/legal/capturas **pendientes opcionales** |

---

## 7. Estado de las piezas útiles del original (tras la implementación)

**Ya portadas:**
1. **`CalculateMaxPlanetFields`** (`field_max + terraformer*5 + moon_base*3`): bloquea construcciones sin campos y persiste `field_current` (`build_handler.go`, `build_queue.go`, `availability.ts`).
2. **`isModuleAvailable` / `Config.moduls`**: 43 banderas editables en `/admin`, aplicadas en handlers y misiones, menú oculto según permisos.
3. **`CheckNoobProtec`** exacto (`noobprotectiontime` como umbral de puntos, `noobprotectionmulti`, `INACTIVE=604800s`).
4. **`GalaxyRows::inMissileRange`** + `getMissileRange` (`max(impulse*5-1,0)`, misma galaxia) en misión 10.
5. **`GetMaxFleetSlots`** (`1 + computer_tech`) y **`getMaxConstructibleRockets`** (`502 + 2*503 <= silo*10*max(1,silo_factor)`).
6. **`ShowLostPasswordPage` + `Mail.class.php`**: `/api/auth/lostpassword` y `/api/auth/resetpassword`, tabla `password_resets`, SMTP SSL/STARTTLS con stdlib y token de desarrollo sin SMTP.
7. **`BBCode.class.php`**: `frontend/src/lib/bbcode.ts` con escape XSS en mensajes, notas y chat de alianza.
8. **i18n**: 9 idiomas y 971 claves de `language/<idioma>/INGAME.php` sincronizadas por `scripts/sync-i18n.mjs`, selector con banderas originales y menú traducido.
9. **`class.statbuilder.php`**: `stat_settings`, `stat`, `stat_level` escalan puntos y ocultan staff en `/api/statistics`.
10. **Panel admin avanzado**: giveaway, mensaje masivo, flotas en vuelo/cancelación, logs de eventos y ejecución manual de cron diario/limpiador.
11. **Recursos auxiliares**: 23 emoticones, 8 sonidos de alerta y 247 banderas del original conectados a chat y registro.

**Completado en la última pasada:**
- **`Universe.class.php` / multiuniverso**: registro `universes` (migración 021), un pool y BD aislada por universo montado en `/u/{id}`, creación desde `/api/admin/universes` clonando `schema.sql`, selector en la portada y prefijo automático en `api.ts`/`wsUrl()`. Probado en `TestMultiUniverse` (token del universo 2 inválido en el 1).
- **`getFactors` / `getBonusList`**: `internal/officier/bonus.go` centraliza los bonos por oficial y clave (`FactorFor`, `FactorSum`), y `Compute` se deriva de esa tabla; sin inventar valores ausentes del snapshot.
