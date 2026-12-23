// Lore unificado de 2MOONS: Second Genesis para la consola SvelteKit.
export interface SagaStage {
	index: string;
	era: string;
	title: string;
	summary: string;
}

export interface LoreChapter {
	id: string;
	era: string;
	title: string;
	summary: string;
	body: string;
	image: string;
}

export interface SectorChronicle {
	galaxy: number;
	name: string;
	status: string;
	description: string;
}

export const SAGA_TIMELINE: SagaStage[] = [
	{
		index: '01',
		era: 'Primer Ciclo · La Era de las Lunas Gemelas',
		title: 'El Pacto Orbital',
		summary: 'Las primeras flotas humanas unificaron las galaxias mediante redes de portales lunares y sensores de falange.'
	},
	{
		index: '02',
		era: 'El Colapso · El Gran Silencio',
		title: 'La Caída de la Red',
		summary: 'La sobreexplotación de Materia Oscura fracturó el hiperespacio, apagando los faros entre sectores durante siglos.'
	},
	{
		index: '03',
		era: 'Segundo Génesis · Renacimiento',
		title: 'Reapertura de las Órbitas',
		summary: 'Nuevos comandantes despiertan en las Nueve Galaxias para reconstruir colonias, recuperar reliquias y disputar la hegemonía.'
	}
];

export const LORE_CHAPTERS: LoreChapter[] = [
	{
		id: 'genesis',
		era: 'Capítulo I · Año 0 SG',
		title: 'La Señal del Segundo Génesis',
		summary: 'Un pulso subespacial reactivó los astilleros dormidos de los mundos núcleo.',
		body: 'Tras generaciones de aislamiento, las balizas de las antiguas Lunas Gemelas emitieron una única secuencia de calibración. Cada colonia operativa volvió a enlazar sus reactores y abrió el registro de flotas.',
		image: '/images/art/hero_space_command.jpg'
	},
	{
		id: 'industry',
		era: 'Capítulo II · Infraestructura',
		title: 'Forja Orbital y Energía de Fusión',
		summary: 'Metal, Cristal y Deuterio sostienen la expansión más allá de la órbita natal.',
		body: 'Los complejos mineros automatizados y los silos blindados permiten mantener colonias autosuficientes mientras las plantas solares y de fusión equilibran la carga energética de cada planeta.',
		image: '/images/art/art_buildings_complex.jpg'
	},
	{
		id: 'science',
		era: 'Capítulo III · Investigación',
		title: 'La Red Intergaláctica',
		summary: 'Laboratorios enlazados comparten cálculo cuántico para acelerar propulsión y escudos.',
		body: 'Ningún imperio sobrevive solo. Los descubrimientos en física de hiperespacio, plasma y gravitón deciden qué flotas dominarán la frontera profunda.',
		image: '/images/art/art_research_lab.jpg'
	},
	{
		id: 'warfare',
		era: 'Capítulo IV · Flotas',
		title: 'Soberanía Lunar y Salto Cuántico',
		summary: 'Las lunas forjadas en combate albergan sensores de falange y portales de salto.',
		body: 'En las órbita de escombros nacen los bastiones lunares. Controlar una luna equivale a vigilar sistemas vecinos y proyectar flotas enteras al instante.',
		image: '/images/art/planet_moon_selene.jpg'
	}
];

export const SECTOR_CHRONICLES: SectorChronicle[] = [
	{ galaxy: 1, name: 'Núcleo Primordial', status: 'Consolidado', description: 'Cuna del Segundo Génesis y mayor densidad de colonias activas.' },
	{ galaxy: 2, name: 'Cinturón de Vesta', status: 'En disputa', description: 'Corredor industrial con ricos depósitos de cristal y tráfico intenso.' },
	{ galaxy: 3, name: 'Borde de Selene', status: 'Vigilado', description: 'Sector estratégico repleto de reliquias del Primer Ciclo y puestos lunares.' },
	{ galaxy: 4, name: 'Fosa de Deuterio', status: 'Industrial', description: 'Gigantes gaseosos helados ideales para sintetizar combustible pesado.' },
	{ galaxy: 5, name: 'Pasillo de Orión', status: 'Frontera', description: 'Rutas largas de despliegue y frecuentes incursiones de flotas renegadas.' },
	{ galaxy: 6, name: 'Arco de Ceniza', status: 'Hostil', description: 'Antiguos campos de batalla con escombros reciclables de alto valor.' },
	{ galaxy: 7, name: 'Nube de Éter', status: 'Inestable', description: 'Anomalías subespaciales con expediciones de alta recompensa.' },
	{ galaxy: 8, name: 'Umbral de Helios', status: 'Remoto', description: 'Sistemas dispersos elegidos para refugios de alianzas y flotas de reserva.' },
	{ galaxy: 9, name: 'Vacío Exterior', status: 'Desconocido', description: 'Más allá de las balizas calibradas: territorio de pioneros y exploradores.' }
];
