# DeepWiki Q&A with Code Context for Repository: steemnova/steemnova
## Q1
Dame una esteuctura completa de como esta estructurado el codigo en un mapa md, tanto a nivel físico como a nivel lógico. La idea es tener un profundo conocimiento de todo el repsositorio
## SteemNova (fork de 2Moons) — Mapa de estructura física y lógica
Mapa del motor de browsergame SteemNova, un fork de 2Moons en PHP con arquitectura de páginas por modo (LOGIN/INGAME/ADMIN/CRON), Smarty para vistas, y capas de misiones de flotas, cronjobs y autenticación externa (SteemConnect). Puntos de entrada clave: [1a] game.php, [2a] includes/common.php, [4a] Cronjob::execute, [5a] MissionCaseAttack, [6a] ShowSteemconnectPage.
### 1. Dispatch dinámico de páginas en modo INGAME
Ruta de entrada del juego: game.php resuelve dinámicamente qué clase de página instanciar según el parámetro GET 'page' y ejecuta el método 'mode' correspondiente. Complementa el trace 2 (bootstrap común) y el trace 3 (renderizado).
### 1a. Definición de modo (`game.php:18`)
Fija el modo global INGAME que condiciona el bootstrap en common.php
```text
define('MODE', 'INGAME');
```
### 1b. Carga bootstrap (`game.php:25`)
Ejecuta sesión, DB, usuario, planeta (ver trace 2)
```text
require 'includes/common.php';
```
### 1c. Lectura de parámetro page (`game.php:28`)
Determina qué página mostrar, por defecto 'overview'
```text
$page = HTTP::_GP('page', 'overview');
```
### 1d. Construcción del nombre de clase (`game.php:31`)
Convención Show{Page}Page para resolver el controlador
```text
$pageClass = 'Show'.ucwords($page).'Page';
```
### 1e. Carga de la clase de página (`game.php:40`)
Incluye el archivo includes/pages/game/{pageClass}.class.php
```text
require $path;
```
### 1f. Instanciación (`game.php:42`)
Constructor de AbstractGamePage se ejecuta (ver trace 3)
```text
$pageObj = new $pageClass;
```
### 1g. Invocación del método controlador (`game.php:62`)
Ejecuta el método correspondiente al parámetro 'mode' (por defecto 'show')
```text
$pageObj->{$mode}();
```
### 2. Bootstrap común: sesión, base de datos y estado del jugador
includes/common.php es el núcleo compartido por LOGIN/INGAME/ADMIN/CRON; carga clases base, valida sesión, e hidrata $USER y $PLANET globales usados por todas las páginas (ver trace 1 y 3).
### 2a. Carga capa de datos (`common.php:53`)
Singleton Database::get() usado en todo el sistema
```text
require 'includes/classes/Database.class.php';
```
### 2b. Carga de sesión (`common.php:115`)
Recupera la sesión activa del usuario desde cookie/DB
```text
$session = Session::load();
```
### 2c. Validación de sesión (`common.php:118`)
Redirige a index.php?code=3 si la sesión no es válida
```text
if(!$session->isValidSession())
```
### 2d. Carga de usuario (`common.php:144`)
Query que trae datos del usuario + conteo de mensajes no leídos
```text
$USER = $db->selectSingle($sql, array(...));
```
### 2e. Carga de planeta activo (`common.php:189`)
Hidrata el planeta seleccionado en sesión
```text
$PLANET = $db->selectSingle($sql, array(':planetId' => $session->planetId));
```
### 2f. Carga de todos los planetas del usuario (`common.php:211`)
Usado luego para el selector de planetas en la navegación
```text
$USER['PLANETS'] = getPlanets($USER);
```
### 3. Ciclo de vida de una página del juego (render con Smarty)
AbstractGamePage es la clase base de todas las Show*Page en includes/pages/game/; gestiona economía, plantillas y el render final. Consumido directamente después del dispatch del trace 1.
### 3a. Inicialización de economía (`AbstractGamePage.class.php:41`)
Calcula recursos acumulados del planeta desde la última visita
```text
$this->ecoObj = new ResourceUpdate();
```
### 3b. Cálculo de recursos (`AbstractGamePage.class.php:42`)
Aplica producción por hora transcurrida en el planeta activo
```text
$this->ecoObj->CalcResource();
```
### 3c. Inicialización de plantilla Smarty (`AbstractGamePage.class.php:44`)
Crea instancia de template y fija el directorio 'game/'
```text
$this->initTemplate();
```
### 3d. Método display (`AbstractGamePage.class.php:249`)
Punto central donde toda página termina renderizando su vista
```text
protected function display($file) {
```
### 3e. Persistencia antes de render (`AbstractGamePage.class.php:252`)
Guarda cambios de recursos del planeta en BD (SavePlanetToDB)
```text
$this->save();
```
### 3f. Render final Smarty (`AbstractGamePage.class.php:270`)
Compone layout full/ajax/popup con la plantilla específica de la página
```text
$this->tplObj->display('extends:layout.'.$this->getWindow().'.tpl|'.$file);
```
### 4. Ejecución y reprogramación de un cronjob
Cronjob.class.php orquesta tareas periódicas (limpieza, estadísticas, referidos) definidas en includes/classes/cronjob/; usa tdcron para calcular próxima ejecución. Se invoca desde cronjob.php y desde AbstractGamePage::getCronjobsTodo (trace 3).
### 4a. Punto de entrada de ejecución (`Cronjob.class.php:25`)
Recibe el id del cronjob a correr, invocado desde cronjob.php
```text
static function execute($cronjobID)
```
### 4b. Bloqueo del cronjob (`Cronjob.class.php:45`)
Evita ejecuciones concurrentes del mismo job
```text
$db->update($sql, array(':lock' => $lockToken, ':cronjobId' => $cronjobID));
```
### 4c. Carga de la clase de tarea (`Cronjob.class.php:53`)
Incluye includes/classes/cronjob/{ClassName}.class.php
```text
require_once($cronjobPath);
```
### 4d. Ejecución de la tarea (`Cronjob.class.php:57`)
Implementa CronjobTask.interface.php (ej. DailyCronjob, StatisticCronjob)
```text
$cronjobObj->run();
```
### 4e. Recalcular próxima ejecución (`Cronjob.class.php:59`)
Usa tdCron::getNextOccurrence sobre expresión tipo crontab
```text
self::reCalculateCronjobs($cronjobID);
```
### 4f. Registro en log (`Cronjob.class.php:69`)
Inserta fila en %%CRONJOBS_LOG%% con el token de ejecución
```text
$db->insert($sql, array(':cronjobId' => $cronjobID, ...));
```
### 5. Resolución de una misión de flota (ataque)
Las clases MissionCase* en includes/classes/missions/ implementan Mission.interface.php y son invocadas por FleetHandler cuando una flota llega a su destino; forman parte del motor de juego consumido en modo INGAME (trace 2).
### 5a. Carga del manejador de flotas (`common.php:129`)
Se incluye en cada request INGAME si el módulo de eventos de flota está activo
```text
require('includes/FleetHandler.php');
```
### 5b. Contrato de misión (`Mission.interface.php:1`)
Define el método que cada MissionCase debe implementar para resolver su lógica
```text
interface Mission
```
### 5c. Caso de misión: Ataque (`MissionCaseAttack.class.php:1`)
Implementa la resolución de batalla cuando la flota llega al planeta objetivo
```text
class MissionCaseAttack
```
### 6. Autenticación externa vía SteemConnect (integración específica de SteemNova)
Flujo de login diferenciador de este fork: index.php detecta el callback de SteemConnectv2 y delega en ShowSteemconnectPage, que usa la clase extauth/steemconnect.class.php implementando externalAuth.interface.php. Relacionado con el trace 1 (dispatch) pero en modo LOGIN.
### 6a. Modo LOGIN (`index.php:18`)
Condiciona el bootstrap en common.php para la rama LOGIN
```text
define('MODE', 'LOGIN');
```
### 6b. Detección de callback OAuth (`index.php:32`)
Fuerza el uso de ShowSteemconnectPage independientemente del parámetro 'page'
```text
if(isset($_REQUEST['access_token'])) // SteemConnectv2 callback
```
### 6c. Selección forzada de controlador (`index.php:34`)
Sobrescribe la resolución dinámica normal de página
```text
$pageClass = 'ShowSteemconnectPage';
```
### 6d. Controlador de callback (`ShowSteemconnectPage.class.php:1`)
Procesa el access_token recibido y crea/vincula la cuenta de usuario
```text
class ShowSteemconnectPage extends AbstractLoginPage
```
### 6e. Adaptador de autenticación externa (`steemconnect.class.php:1`)
Encapsula las llamadas a la API de Steem Connect (obtención de perfil/cuenta)
```text
class SteemConnect implements externalAuth
```
### 7. Instalación inicial del juego
install/index.php es el wizard invocado automáticamente por common.php cuando falta includes/config.php o la BD requiere upgrade (ver trace 2); crea el esquema desde install.sql.
### 7a. Redirección a instalador (`common.php:77`)
Se dispara si includes/config.php no existe o está vacío
```text
HTTP::redirectTo('install/index.php');
```
### 7b. Redirección a upgrade (`common.php:91`)
Se dispara si dbVersion < DB_VERSION_REQUIRED
```text
HTTP::redirectTo('install/index.php?mode=upgrade');
```
### 7c. Esquema base de datos (`install.sql:1`)
Script SQL que crea todas las tablas listadas en includes/dbtables.php
```text
install/install.sql
```
### 7d. Migraciones incrementales (`migrations:1`)
Scripts de actualización de esquema aplicados por el wizard en modo upgrade
```text
install/migrations/
```
