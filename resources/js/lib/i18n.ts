// FR/EN: French is the key, English the translation, as in the TS cockpit's `t()`. The language comes from the
// page (cookie `lang`, set in Réglages) and is read once at boot: changing it reloads the page.

export type Lang = 'fr' | 'en';

let lang: Lang = 'fr';

export function setLang(l: unknown) {
    lang = l === 'en' ? 'en' : 'fr';
}

export const currentLang = () => lang;
export const locale = () => (lang === 'en' ? 'en-GB' : 'fr-FR');

export const EN: Record<string, string> = {
    // navigation and pages
    "Aujourd'hui": 'Today',
    Jour: 'Day',
    Semaine: 'Week',
    Todos: 'Todos',
    Routines: 'Routines',
    Brain: 'Brain',
    Objectifs: 'Goals',
    Récompenses: 'Rewards',
    Listes: 'Lists',
    WhatsApp: 'WhatsApp',
    Messages: 'Messages',
    'Non lié — liaison à faire par le propriétaire': 'Not linked — linking to be done by the owner',
    'Non connecté : aucun appareil lié ou WhatsApp injoignable':
        'Not connected: no linked device or WhatsApp unreachable',
    Connecté: 'Connected',
    'Réponse automatique : allumée': 'Auto-reply: on',
    'Réponse automatique : éteinte': 'Auto-reply: off',
    'Un message ne part que sur ton clic.': 'A message is only sent when you click.',
    "Le connecteur est éteint sur cette instance : aucun appareil n'est lié et aucun message n'est lu.":
        'The connector is off on this instance: no device is linked and no message is read.',
    Conversations: 'Chats',
    'Aucun message.': 'No messages.',
    Brouillon: 'Draft',
    'Écris ta réponse…': 'Write your reply…',
    'Demander au brain n’est pas branché ici.': 'Ask the brain is not set up here.',
    'Proposer un brouillon': 'Suggest a draft',
    'Garder le brouillon': 'Keep the draft',
    Envoyer: 'Send',
    "WhatsApp n'est pas lié sur cette instance : rien n'est parti.":
        'WhatsApp is not linked on this instance: nothing was sent.',
    "WhatsApp n'est pas lié sur cette instance.": 'WhatsApp is not linked on this instance.',
    "Le message n'est pas parti : WhatsApp n'est pas connecté.": 'The message was not sent: WhatsApp is not connected.',
    'Message envoyé.': 'Message sent.',
    'Brouillon gardé.': 'Draft kept.',
    "Brouillon proposé : relis-le avant d'envoyer.": 'Draft suggested: read it before sending.',
    'Cette conversation est vide.': 'This chat is empty.',
    Revue: 'Review',
    'Chaque semaine': 'Every week',
    'À trier': 'To sort out',
    'Rien à trier : aucune todo oubliée depuis 30 jours.': 'Nothing to sort out: no todo forgotten for 30 days.',
    'j sans changement': 'd unchanged',
    'Lignes du brain à corriger': 'Brain lines to fix',
    'Tout est lisible.': 'Everything is readable.',
    'Valeurs écrites à la main que le cockpit ignore : corrige-les dans le fichier.':
        'Hand-written values the cockpit ignores: fix them in the file.',
    Échanger: 'Redeem',
    'Échanger :': 'Redeem:',
    Favoris: 'Bookmarks',
    'Sans dossier': 'No folder',
    'Désépingler :': 'Unpin:',
    'Épingler :': 'Pin:',
    'Déplacer :': 'Move:',
    Archiver: 'Archive',
    'Supprimer :': 'Delete:',
    Lien: 'Link',
    'Titre (facultatif)': 'Title (optional)',
    Titre: 'Title',
    Dossier: 'Folder',
    'Boîte de réception': 'Inbox',
    Épinglés: 'Pinned',
    Réglages: 'Settings',
    'Domaines et projets': 'Areas and projects',
    Domaines: 'Areas',
    'Navigation principale': 'Main navigation',
    "Version d'essai en Go : elle écrit dans sa propre copie du brain, jamais envoyée. Le vrai cockpit reste la référence.":
        'Trial version in Go: it writes to its own copy of the brain, never sent. The real cockpit stays the reference.',
    Fermer: 'Close',
    'Cockpit Go': 'Cockpit Go',
    '45m': '45m',
    '45m, 1h30': '45m, 1h30',
    Annuler: 'Undo',
    // todos
    'Nouvelle todo': 'New todo',
    'Appeler la banque': 'Call the bank',
    'Projet ou domaine': 'Project or area',
    Échéance: 'Deadline',
    Durée: 'Duration',
    Ajouter: 'Add',
    'en retard': 'late',
    "aujourd'hui": 'today',
    'à venir': 'upcoming',
    'sans échéance': 'no deadline',
    'En retard': 'Late',
    'À venir': 'Upcoming',
    'Rien en retard.': 'Nothing late.',
    "Rien de prévu aujourd'hui.": 'Nothing planned today.',
    'Rien à venir.': 'Nothing upcoming.',
    Fait: 'Done',
    'Reporter à…': 'Move to…',
    Reporter: 'Move',
    Modifier: 'Edit',
    Texte: 'Text',
    Enregistrer: 'Save',
    'Choisir un jour': 'Pick a day',
    'Marquer comme faite :': 'Mark as done:',
    Demain: 'Tomorrow',
    'Lundi prochain': 'Next Monday',
    'Fin de semaine': 'End of the week',
    // today and week
    'Prochaine tâche': 'Next task',
    'Rien à faire : profite.': 'Nothing to do: enjoy.',
    'Pourquoi :': 'Why:',
    'En cours': 'In progress',
    "À faire aujourd'hui": 'To do today',
    'Rien de prévu ni en retard.': 'Nothing planned or late.',
    '7 jours': '7 days',
    'sans durée : la charge est au moins celle-ci.': 'without a duration: the load is at least this.',
    Zoom: 'Zoom',
    '3 jours': '3 days',
    Mois: 'Month',
    Avant: 'Before',
    Après: 'After',
    Matin: 'Morning',
    'Après-midi': 'Afternoon',
    Soir: 'Evening',
    'Dans la journée': 'During the day',
    "N'importe quand": 'Any time',
    // routines
    "à faire aujourd'hui": 'to do today',
    faites: 'done',
    'Rien à ce moment de la journée.': 'Nothing at this time of day.',
    "Pas aujourd'hui": 'Not today',
    'cette semaine': 'this week',
    'ne rate pas 2 fois': "don't miss twice",
    'Valider :': 'Check in:',
    'Retirer la validation :': 'Take back the check-in:',
    // brain
    Accueil: 'Home',
    Arborescence: 'Tree',
    Carte: 'Map',
    Demander: 'Ask',
    'Chercher une note…': 'Search a note…',
    'Chercher dans le brain': 'Search the brain',
    'Par où commencer': 'Where to start',
    'Livres lus': 'Books read',
    'Dernières sources': 'Latest sources',
    'Aucun livre lu noté.': 'No book read yet.',
    'Aucune source classée.': 'No source filed.',
    'Santé du brain': 'Brain health',
    'Liens cassés': 'Broken links',
    'Aucun lien cassé.': 'No broken link.',
    'À distiller': 'To distil',
    'Tout est distillé.': 'Everything is distilled.',
    "→ une note qui n'existe pas": '→ a note that does not exist',
    Projets: 'Projects',
    Ressources: 'Resources',
    Archives: 'Archives',
    Racine: 'Root',
    Livres: 'Books',
    Sources: 'Sources',
    Tout: 'All',
    notes: 'notes',
    'ce qui a une fin et une date': 'what has an end and a date',
    'ce que tu entretiens toujours': 'what you always keep up',
    'livres, sources, idées, journal, listes': 'books, sources, ideas, journal, lists',
    'projets finis ou abandonnés': 'finished or dropped projects',
    Recherche: 'Search',
    Filtre: 'Filter',
    "Tape un mot du titre ou du texte d'une note.": "Type a word of a note's title or text.",
    'Aucune note ne contient': 'No note contains',
    'Carte du brain': 'Brain map',
    'Masquer le privé': 'Hide private',
    'Survole ou touche un point pour voir la note.': 'Hover or tap a dot to see the note.',
    'Carte des notes et de leurs liens': 'Map of the notes and their links',
    liens: 'links',
    lien: 'link',
    // ask
    'Demander au brain': 'Ask the brain',
    "Pas branché sur cette instance : aucun moteur n'est configuré, aucune question ne part.":
        'Not set up on this instance: no engine is configured, no question goes out.',
    'Pose une question à tes notes…': 'Ask your notes a question…',
    'Ta question au brain': 'Your question to the brain',
    'Je cherche…': 'Searching…',
    'La réponse vient seulement de tes pages, chacune citée.': 'The answer comes only from your pages, each one cited.',
    'Au plus': 'At most',
    'questions par heure · ce mois-ci :': 'questions an hour · this month:',
    sur: 'of',
    Réponse: 'Answer',
    'Pages citées': 'Pages cited',
    'Répondu par': 'Answered by',
    // goals, rewards, lists
    Objectif: 'Goal',
    Avancement: 'Progress',
    'proposé — à valider': 'proposed — to validate',
    'en pause': 'paused',
    'mesure à suivre ailleurs': 'measure tracked elsewhere',
    ouvertes: 'open',
    'Dans le plan': 'On plan',
    'En avance sur le plan': 'Ahead of plan',
    Points: 'Points',
    'à dépenser': 'to spend',
    'de Karma': 'Karma',
    'sur 30 jours': 'over 30 days',
    'Paliers de Karma': 'Karma tiers',
    'Aucun palier.': 'No tier.',
    débloqué: 'unlocked',
    'À échanger': 'To redeem',
    'Prix à fixer': 'Price to set',
    'Ajouter un élément': 'Add an item',
    'Ajouter à': 'Add to',
    'Cocher :': 'Tick:',
    'Décocher :': 'Untick:',
    'Monter :': 'Move up:',
    'Descendre :': 'Move down:',
    // settings
    Notifications: 'Notifications',
    'Le récap du soir part à 21h (heure de Paris) : ce qui est fait, les routines qui restent, « Humeur ? ».':
        'The evening recap goes at 9 pm (Paris time): what is done, the routines left, « Mood? ».',
    'Aucun appareil abonné.': 'No device subscribed.',
    'appareil(s) abonné(s).': 'device(s) subscribed.',
    'Cet appareil reçoit les notifications.': 'This device gets the notifications.',
    "Ce navigateur ne gère pas les notifications (sur iPhone : ajoute d'abord l'app à l'écran d'accueil).":
        'This browser does not handle notifications (on iPhone: add the app to the home screen first).',
    'Activer sur cet appareil': 'Turn on for this device',
    'Désactiver sur cet appareil': 'Turn off for this device',
    'Envoyer un test': 'Send a test',
    'Les notifications sont refusées dans le navigateur : autorise-les dans ses réglages.':
        'Notifications are blocked in the browser: allow them in its settings.',
    "L'abonnement n'a pas pu se faire sur cet appareil.": 'The subscription failed on this device.',
    Agenda: 'Calendar',
    "Agenda Google non branché sur cette instance : la charge ne compte pas l'agenda. Rien n'est jamais écrit dans ton agenda.":
        'Google Calendar is not set up on this instance: the load does not count the calendar. Nothing is ever written to your calendar.',
    'Agenda branché : ses événements comptent dans la charge, en lecture seule.':
        'Calendar set up: its events count in the load, read only.',
    Palette: 'Palette',
    'Suivre le système': 'Follow the system',
    'Palette de nuit': 'Night palette',
    Clair: 'Light',
    Sombre: 'Dark',
    'Hors ligne : la page affichée est la dernière vue enregistrée.': 'Offline: this is the last page saved.',
    'cochée(s) hors ligne, en attente du réseau.': 'ticked offline, waiting for the network.',
    // toasts and refusals (server)
    'Annulé.': 'Undone.',
    "Rien n'a changé.": 'Nothing changed.',
    'Ce fichier est en cours de modification ailleurs : réessaie dans un instant.':
        'This file is being edited elsewhere: try again in a moment.',
    "La page n'était plus à jour : recharge et réessaie.": 'The page was out of date: reload and try again.',
    "Ce changement ne vient pas du cockpit : rien n'a été annulé.":
        'This change is not from the cockpit: nothing was undone.',
    "Impossible d'annuler : le fichier a changé depuis.": 'Cannot undo: the file changed since.',
    "Cette demande n'est pas valide.": 'This request is not valid.',
    'Pas assez de points pour cet échange.': 'Not enough points for this reward.',
    "Demander au brain n'est pas branché sur cette instance.": 'Ask the brain is not set up on this instance.',
    'Plafond du mois atteint : plus de question payante avant le mois prochain.':
        'Monthly cap reached: no more paid question until next month.',
    "Aucun moteur n'a pu répondre. Réessaie dans un moment.": 'No engine could answer. Try again in a moment.',
    'Notifications activées sur cet appareil.': 'Notifications turned on for this device.',
    'Notifications désactivées sur cet appareil.': 'Notifications turned off for this device.',
    'Notification de test envoyée.': 'Test notification sent.',
    "La notification de test n'est pas partie.": 'The test notification did not go.',
    // load and cadence words (server)
    'rien de prévu': 'nothing planned',
    'au-delà du temps libre': 'past the free time',
    'presque plein': 'almost full',
    'tous les jours': 'every day',
    'en semaine': 'weekdays',
    'un jour sur deux': 'every other day',
    'en focus': 'in focus',
    "prévue aujourd'hui": 'planned today',
    'prévue et pas faite': 'planned and not done',
    "bloquée à l'agenda": 'booked in the calendar',
    "échéance aujourd'hui": 'due today',
    'priorité haute': 'high priority',
    actif: 'active',
    terminé: 'done',
    'un jour': 'someday',
    Français: 'Français',
    English: 'English',
    j: 'd',
    sem: 'wk',
    fois: '×',
    Langue: 'Language',
};

const DAYS: Record<string, string> = {
    lundi: 'Mondays',
    mardi: 'Tuesdays',
    mercredi: 'Wednesdays',
    jeudi: 'Thursdays',
    vendredi: 'Fridays',
    samedi: 'Saturdays',
    dimanche: 'Sundays',
};
const DOW: Record<string, string> = {
    lun: 'Mon',
    mar: 'Tue',
    mer: 'Wed',
    jeu: 'Thu',
    ven: 'Fri',
    sam: 'Sat',
    dim: 'Sun',
};
const MONTHS: Record<string, string> = {
    'janv.': 'Jan',
    'févr.': 'Feb',
    mars: 'Mar',
    'avr.': 'Apr',
    mai: 'May',
    juin: 'Jun',
    'juil.': 'Jul',
    août: 'Aug',
    'sept.': 'Sep',
    'oct.': 'Oct',
    'nov.': 'Nov',
    'déc.': 'Dec',
};

// Strings the server composes (load phrases, due labels, cadences, messages): translated piece by piece.
const PATTERNS: [RegExp, (...m: string[]) => string][] = [
    [/^(.+) prévues$/, (_, m) => `${m} planned`],
    [/^(.+) en retard$/, (_, m) => `${m} late`],
    [/^(.+) d'agenda$/, (_, m) => `${m} of calendar`],
    [/^(.+) libres$/, (_, m) => `${m} free`],
    [/^reste (.+)$/, (_, m) => `${m} left`],
    [/^dépasse de (.+)$/, (_, m) => `${m} over`],
    [/^(\d+)×\/semaine$/, (_, n) => `${n}×/week`],
    [/^tous les (\d+) jours$/, (_, n) => `every ${n} days`],
    [/^le (lundi|mardi|mercredi|jeudi|vendredi|samedi|dimanche)$/, (_, d) => `on ${DAYS[d]}`],
    [
        /^((?:lun|mar|mer|jeu|ven|sam|dim)(?:, (?:lun|mar|mer|jeu|ven|sam|dim))+)$/,
        (_, l) =>
            l
                .split(', ')
                .map((d) => DOW[d])
                .join(', '),
    ],
    [/^échéance dans (\d+) j$/, (_, n) => `due in ${n} d`],
    [
        /^(\d{1,2}) (janv\.|févr\.|mars|avr\.|mai|juin|juil\.|août|sept\.|oct\.|nov\.|déc\.)( \d{4})?$/,
        (_, d, mo, y = '') => `${d} ${MONTHS[mo]}${y}`,
    ],
    [
        /^(janv\.|févr\.|mars|avr\.|mai|juin|juil\.|août|sept\.|oct\.|nov\.|déc\.) (\d{4})$/,
        (_, mo, y) => `${MONTHS[mo]} ${y}`,
    ],
    [/^T([1-4]) (\d{4})$/, (_, q, y) => `Q${q} ${y}`],
    [/^En retard sur le plan \((\d+) attendus\)$/, (_, n) => `Behind plan (${n} expected)`],
    [/^Fait : (.+)$/, (_, x) => `Done: ${x}`],
    [/^Ajoutée : (.+)$/, (_, x) => `Added: ${x}`],
    [/^Modifiée : (.+)$/, (_, x) => `Edited: ${x}`],
    [/^Reportée au (.+?) : (.+)$/, (_, d, x) => `Moved to ${tr(d)}: ${x}`],
    [/^Validée : (.+)$/, (_, x) => `Checked in: ${x}`],
    [/^Plus validée aujourd'hui : (.+)$/, (_, x) => `No longer checked in today: ${x}`],
    [/^Liste mise à jour : (.+)$/, (_, x) => `List updated: ${x}`],
    [/^Échangé : (.+)$/, (_, x) => `Redeemed: ${x}`],
    [/^moment de la journée illisible : (.+)$/, (_, x) => `unreadable time of day: ${x}`],
    [/^objectif inconnu : (.+)$/, (_, x) => `unknown goal: ${x}`],
    [/^Favoris mis à jour : (.+)$/, (_, x) => `Bookmarks updated: ${x}`],
    [
        /^Tu as déjà posé (\d+) questions dans l'heure : réessaie un peu plus tard\.$/,
        (_, n) => `You already asked ${n} questions this hour: try again a bit later.`,
    ],
];

function tr(s: string): string {
    const direct = EN[s];
    if (direct !== undefined) return direct;
    for (const [re, to] of PATTERNS) {
        const m = re.exec(s);
        if (m) return to(...m);
    }
    // a phrase of parts joined by « · » or « — » (the load phrase)
    if (s.includes(' · ') || s.includes(' — ')) {
        return s
            .split(' — ')
            .map((half) =>
                half
                    .split(' · ')
                    .map((p) => tr(p))
                    .join(' · '),
            )
            .join(' — ');
    }
    return s;
}

/** The text in the page's language: French as written, English from the dictionary or the server patterns. */
export function t(s: string): string {
    return lang === 'en' ? tr(s) : s;
}
