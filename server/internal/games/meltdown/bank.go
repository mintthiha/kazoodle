package meltdown

// The question bank. Rules for adding one:
//
//   - Harmless and opinion-based: the answer should be something a person
//     would happily say out loud, so that putting it somewhere else is the
//     joke.
//   - Open-ended. A yes/no question gives the twister nothing to work with.
//   - Answers that can be read more than one way are the best ones.
//   - edgy marks a question a family-friendly match leaves out.
//   - Both languages. French uses the informal "tu", as friends would.
//
// Categories are for whoever curates the bank; selection does not use them.

var questionBank = []question{
	// ── everyday ──
	{id: "rainy-sunday", category: "everyday", text: l("What's the best way to spend a rainy Sunday?", "Quelle est la meilleure façon de passer un dimanche pluvieux ?")},
	{id: "always-carry", category: "everyday", text: l("What's something you always carry with you?", "Qu'est-ce que tu as toujours sur toi ?")},
	{id: "devastated-lose", category: "everyday", text: l("What's an object you'd be devastated to lose?", "Quel objet serais-tu anéanti de perdre ?")},
	{id: "sleep-secret", category: "everyday", text: l("What's your secret to a good night's sleep?", "Quel est ton secret pour bien dormir ?")},
	{id: "satisfying-sound", category: "everyday", text: l("What's the most satisfying sound in the world?", "Quel est le bruit le plus satisfaisant au monde ?")},
	{id: "get-home", category: "everyday", text: l("What's the first thing you do when you get home?", "Quelle est la première chose que tu fais en rentrant chez toi ?")},
	{id: "ideal-neighbour", category: "everyday", text: l("Describe your ideal neighbour.", "Décris ton voisin idéal.")},
	{id: "late-excuse", category: "everyday", text: l("What's your go-to excuse for being late?", "Quelle est ton excuse habituelle quand tu es en retard ?")},
	{id: "every-morning", category: "everyday", text: l("What do you do every morning without fail?", "Qu'est-ce que tu fais chaque matin sans exception ?")},
	{id: "cant-sleep", category: "everyday", text: l("What do you do when you can't sleep?", "Que fais-tu quand tu n'arrives pas à dormir ?")},
	{id: "bathroom-favourite", category: "everyday", text: l("What's your favourite thing about your bathroom?", "Qu'est-ce que tu préfères dans ta salle de bain ?")},
	{id: "long-day", category: "everyday", text: l("How do you relax after a long day?", "Comment te détends-tu après une longue journée ?")},
	{id: "out-of-bed", category: "everyday", text: l("What gets you out of bed in the morning?", "Qu'est-ce qui te fait sortir du lit le matin ?")},

	// ── relationships ──
	{id: "first-date-advice", category: "relationships", text: l("What's your best advice for a first date?", "Quel est ton meilleur conseil pour un premier rendez-vous ?")},
	{id: "instant-trust", category: "relationships", text: l("What would make you trust someone instantly?", "Qu'est-ce qui te donnerait immédiatement confiance en quelqu'un ?")},
	{id: "nicest-thing", category: "relationships", text: l("What's the nicest thing you can say to someone?", "Quelle est la plus belle chose qu'on puisse dire à quelqu'un ?")},
	{id: "love-language", category: "relationships", text: l("How do you show someone you care?", "Comment montres-tu à quelqu'un que tu tiens à lui ?")},
	{id: "anniversary", category: "relationships", text: l("What would you do on the perfect anniversary?", "Que ferais-tu pour l'anniversaire de couple parfait ?")},
	{id: "dealbreaker", category: "relationships", text: l("What's an instant dealbreaker on a first date?", "Qu'est-ce qui est rédhibitoire à un premier rendez-vous ?")},
	{id: "true-friend", category: "relationships", text: l("How do you know someone is a true friend?", "Comment sais-tu que quelqu'un est un vrai ami ?")},
	{id: "say-sorry", category: "relationships", text: l("What's the best way to say sorry?", "Quelle est la meilleure façon de s'excuser ?")},
	{id: "roommate", category: "relationships", text: l("What do you look for in a roommate?", "Que cherches-tu chez un colocataire ?")},
	{id: "best-gift", category: "relationships", text: l("What's the best gift you've ever received?", "Quel est le plus beau cadeau que tu aies reçu ?")},
	{id: "crush-whisper", category: "relationships", text: l("What would you whisper to your crush?", "Que murmurerais-tu à la personne qui te plaît ?")},
	{id: "long-marriage", category: "relationships", text: l("What's the secret to a long marriage?", "Quel est le secret d'un long mariage ?")},
	{id: "being-single", category: "relationships", text: l("What's the best thing about being single?", "Qu'est-ce qu'il y a de mieux quand on est célibataire ?")},

	// ── food ──
	{id: "on-toast", category: "food", text: l("What's the best thing to put on toast?", "Qu'est-ce qu'on met de meilleur sur une tartine ?")},
	{id: "guilty-snack", category: "food", text: l("What's your guilty-pleasure snack?", "Quel est ton grignotage coupable ?")},
	{id: "secret-ingredient", category: "food", text: l("What's the secret ingredient in your cooking?", "Quel est l'ingrédient secret de ta cuisine ?")},
	{id: "perfect-sandwich", category: "food", text: l("Describe the perfect sandwich.", "Décris le sandwich parfait.")},
	{id: "eat-every-day", category: "food", text: l("What could you happily eat every single day?", "Que pourrais-tu manger tous les jours sans te lasser ?")},
	{id: "weirdest-eaten", category: "food", text: l("What's the weirdest thing you've ever eaten?", "Quelle est la chose la plus bizarre que tu aies mangée ?")},
	{id: "potluck", category: "food", text: l("What's the worst dish to bring to a potluck?", "Quel est le pire plat à apporter à un repas partagé ?")},
	{id: "eggs", category: "food", text: l("How do you like your eggs?", "Comment aimes-tu tes œufs ?")},
	{id: "kitchen-smell", category: "food", text: l("What's the best smell that can come out of a kitchen?", "Quelle est la meilleure odeur qui puisse sortir d'une cuisine ?")},
	{id: "always-order", category: "food", text: l("What do you always order at a restaurant?", "Que commandes-tu toujours au restaurant ?")},
	{id: "last-meal", category: "food", text: l("What would your last meal be?", "Quel serait ton dernier repas ?")},
	{id: "scary-food", category: "food", text: l("What's a food you're secretly scared of?", "De quel aliment as-tu secrètement peur ?")},

	// ── work ──
	{id: "interview-worst", category: "work", text: l("What's the worst thing to say in a job interview?", "Quelle est la pire chose à dire en entretien d'embauche ?")},
	{id: "biggest-strength", category: "work", text: l("What's your greatest strength?", "Quelle est ta plus grande qualité ?")},
	{id: "motivational-poster", category: "work", text: l("What would you write on a motivational poster?", "Qu'écrirais-tu sur une affiche de motivation ?")},
	{id: "look-busy", category: "work", text: l("What's the best way to look busy at work?", "Quelle est la meilleure façon d'avoir l'air occupé au travail ?")},
	{id: "dream-job", category: "work", text: l("What's your dream job, and why?", "Quel est le métier de tes rêves, et pourquoi ?")},
	{id: "boring-meeting", category: "work", text: l("What do you do during a boring meeting?", "Que fais-tu pendant une réunion ennuyeuse ?")},
	{id: "mondays", category: "work", text: l("What's the best thing about Mondays?", "Qu'est-ce qu'il y a de mieux le lundi ?")},
	{id: "retirement-speech", category: "work", text: l("What would you say in your retirement speech?", "Que dirais-tu dans ton discours de départ à la retraite ?")},
	{id: "cv-skill", category: "work", text: l("What's a skill you'd put on your CV that isn't really a skill?", "Quel talent mettrais-tu sur ton CV alors que ce n'en est pas vraiment un ?")},
	{id: "raise-secret", category: "work", text: l("What's the secret to getting a raise?", "Quel est le secret pour obtenir une augmentation ?")},
	{id: "desk-drawer", category: "work", text: l("What do you keep in your desk drawer?", "Que gardes-tu dans le tiroir de ton bureau ?")},
	{id: "coworkers-describe", category: "work", text: l("How would your co-workers describe you?", "Comment tes collègues te décriraient-ils ?")},

	// ── school ──
	{id: "favourite-subject", category: "school", text: l("What was your favourite subject at school, and why?", "Quelle était ta matière préférée à l'école, et pourquoi ?")},
	{id: "homework-excuse", category: "school", text: l("What's the best excuse for not doing your homework?", "Quelle est la meilleure excuse pour ne pas avoir fait ses devoirs ?")},
	{id: "before-graduating", category: "school", text: l("What should every student know before they graduate?", "Que devrait savoir chaque élève avant d'obtenir son diplôme ?")},
	{id: "hard-way", category: "school", text: l("What's something you learned the hard way?", "Qu'est-ce que tu as appris à tes dépens ?")},
	{id: "study-tip", category: "school", text: l("What's the best way to study for a test?", "Quelle est la meilleure façon de réviser pour un examen ?")},
	{id: "would-teach", category: "school", text: l("If you were a teacher, what would you teach?", "Si tu étais prof, qu'enseignerais-tu ?")},
	{id: "useful-lesson", category: "school", text: l("What's the most useful thing you learned at school?", "Quelle est la chose la plus utile que tu aies apprise à l'école ?")},
	{id: "famous-for", category: "school", text: l("What were you known for at school?", "Pour quoi étais-tu connu à l'école ?")},
	{id: "show-and-tell", category: "school", text: l("What would you bring in to show the class today?", "Quel objet apporterais-tu aujourd'hui pour le présenter à la classe ?")},
	{id: "summer-holidays", category: "school", text: l("What's the best part of the summer holidays?", "Qu'est-ce qu'il y a de mieux dans les grandes vacances ?")},
	{id: "parents-lesson", category: "school", text: l("What's a lesson your parents taught you?", "Quelle leçon tes parents t'ont-ils apprise ?")},

	// ── embarrassing ──
	{id: "best-friend-only", category: "embarrassing", text: l("What's something you'd only admit to your best friend?", "Qu'est-ce que tu n'avouerais qu'à ton meilleur ami ?")},
	{id: "search-history", category: "embarrassing", edgy: true, text: l("What's the most embarrassing thing in your search history?", "Quelle est la chose la plus gênante dans ton historique de recherche ?")},
	{id: "secret-song", category: "embarrassing", text: l("What's a song you secretly know every word of?", "Quelle chanson connais-tu secrètement par cœur ?")},
	{id: "nobody-watching", category: "embarrassing", edgy: true, text: l("What's the worst thing you've done when nobody was watching?", "Quelle est la pire chose que tu aies faite quand personne ne regardait ?")},
	{id: "trip-public", category: "embarrassing", text: l("What do you do when you trip in public?", "Que fais-tu quand tu trébuches en public ?")},
	{id: "irrational-fear", category: "embarrassing", text: l("What's your most irrational fear?", "Quelle est ta peur la plus irrationnelle ?")},
	{id: "caught-habit", category: "embarrassing", text: l("What's a habit you'd hate to be caught doing?", "Quelle habitude te ferait honte si on te surprenait ?")},
	{id: "last-lie", category: "embarrassing", edgy: true, text: l("What's the last lie you told?", "Quel est le dernier mensonge que tu as dit ?")},
	{id: "forgot-name", category: "embarrassing", text: l("What do you say when you've forgotten someone's name?", "Que dis-tu quand tu as oublié le prénom de quelqu'un ?")},
	{id: "weirdly-proud", category: "embarrassing", text: l("What's something you're weirdly proud of?", "De quoi es-tu bizarrement fier ?")},
	{id: "last-cried", category: "embarrassing", text: l("What did you last cry about?", "Pour quoi as-tu pleuré la dernière fois ?")},
	{id: "impress-someone", category: "embarrassing", text: l("What's the strangest thing you've done to impress someone?", "Quelle est la chose la plus étrange que tu aies faite pour impressionner quelqu'un ?")},
	{id: "surprisingly-good", category: "embarrassing", text: l("What's something you're surprisingly good at?", "Dans quoi es-tu étonnamment doué ?")},

	// ── hypothetical ──
	{id: "million", category: "hypothetical", text: l("What would you do with a million in cash?", "Que ferais-tu avec un million en liquide ?")},
	{id: "invisible-day", category: "hypothetical", text: l("What would you do if you were invisible for a day?", "Que ferais-tu si tu étais invisible pendant une journée ?")},
	{id: "no-consequences", category: "hypothetical", edgy: true, text: l("What would you do if nothing had consequences for a day?", "Que ferais-tu si rien n'avait de conséquences pendant une journée ?")},
	{id: "superpower", category: "hypothetical", text: l("If you had a superpower, what would you use it for?", "Si tu avais un superpouvoir, à quoi l'utiliserais-tu ?")},
	{id: "swap-boss", category: "hypothetical", text: l("What would you do if you swapped bodies with your boss for a day?", "Que ferais-tu si tu échangeais ton corps avec celui de ton patron pendant une journée ?")},
	{id: "desert-island", category: "hypothetical", text: l("What would you bring to a desert island?", "Qu'emporterais-tu sur une île déserte ?")},
	{id: "yacht-name", category: "hypothetical", text: l("What would you name your yacht?", "Comment appellerais-tu ton yacht ?")},
	{id: "president", category: "hypothetical", text: l("What's the first thing you'd do as president?", "Quelle serait ta première décision si tu devenais président ?")},
	{id: "zombies", category: "hypothetical", text: l("What's your plan for a zombie apocalypse?", "Quel est ton plan en cas d'apocalypse zombie ?")},
	{id: "live-forever", category: "hypothetical", text: l("What would you do if you could live forever?", "Que ferais-tu si tu pouvais vivre éternellement ?")},
	{id: "younger-self", category: "hypothetical", text: l("What would you tell your younger self?", "Que dirais-tu à la version plus jeune de toi ?")},
	{id: "last-person", category: "hypothetical", text: l("What would you do if you were the last person on Earth?", "Que ferais-tu si tu étais la dernière personne sur Terre ?")},
	{id: "free-hour", category: "hypothetical", text: l("What would you do with one extra hour every day?", "Que ferais-tu d'une heure en plus chaque jour ?")},
	{id: "lots-of-money", category: "hypothetical", edgy: true, text: l("What's something you'd do for a lot of money?", "Qu'est-ce que tu ferais pour beaucoup d'argent ?")},

	// ── random nonsense ──
	{id: "greet-horse", category: "nonsense", text: l("What's the polite way to greet a horse?", "Quelle est la façon polie de saluer un cheval ?")},
	{id: "pigeons-talk", category: "nonsense", text: l("What do you think pigeons talk about?", "De quoi parlent les pigeons, à ton avis ?")},
	{id: "banana-way", category: "nonsense", text: l("What's the correct way to eat a banana?", "Quelle est la bonne façon de manger une banane ?")},
	{id: "whats-in-box", category: "nonsense", text: l("What's in the box?", "Qu'y a-t-il dans la boîte ?")},
	{id: "ducks-fight", category: "nonsense", text: l("How many ducks could you take on at once, and how?", "Contre combien de canards pourrais-tu te battre en même temps, et comment ?")},
	{id: "goldfish-name", category: "nonsense", text: l("What's a good name for a goldfish?", "Quel serait un bon nom pour un poisson rouge ?")},
	{id: "pocket-thing", category: "nonsense", text: l("What's the most useful thing to keep in your pocket?", "Quelle est la chose la plus utile à garder dans sa poche ?")},
	{id: "mountaintop", category: "nonsense", text: l("What's the best thing to shout from a mountaintop?", "Quelle est la meilleure chose à crier du haut d'une montagne ?")},
	{id: "suspicious-own", category: "nonsense", edgy: true, text: l("What's the most suspicious thing you own?", "Quelle est la chose la plus suspecte que tu possèdes ?")},
	{id: "bucket-use", category: "nonsense", text: l("What's the best use for a bucket?", "Quel est le meilleur usage d'un seau ?")},
	{id: "time-capsule", category: "nonsense", text: l("What would you put in a time capsule?", "Que mettrais-tu dans une capsule temporelle ?")},
	{id: "perfect-hat", category: "nonsense", text: l("Describe the perfect hat.", "Décris le chapeau parfait.")},
	{id: "wedding-worst", category: "nonsense", text: l("What's the worst thing to do at a wedding?", "Quelle est la pire chose à faire à un mariage ?")},
	{id: "shower-best", category: "nonsense", edgy: true, text: l("What's the best thing to do in the shower?", "Quelle est la meilleure chose à faire sous la douche ?")},
	{id: "fun-at-night", category: "nonsense", edgy: true, text: l("What's the most fun thing to do at night?", "Quelle est la chose la plus amusante à faire la nuit ?")},
	{id: "nobody-home", category: "nonsense", edgy: true, text: l("What do you do when nobody else is home?", "Que fais-tu quand il n'y a personne d'autre à la maison ?")},

	// ── internet culture ──
	{id: "emoji", category: "internet", text: l("What's your most-used emoji, and why?", "Quel émoji utilises-tu le plus, et pourquoi ?")},
	{id: "online-buy", category: "internet", text: l("What's the best thing you've ever bought online?", "Quel est le meilleur achat que tu aies fait en ligne ?")},
	{id: "wifi-down", category: "internet", text: l("What do you do when the wifi goes down?", "Que fais-tu quand le wifi tombe en panne ?")},
	{id: "username", category: "internet", text: l("What would your username be?", "Quel serait ton pseudo ?")},
	{id: "3am-videos", category: "internet", text: l("What kind of videos do you watch at 3 a.m.?", "Quel genre de vidéos regardes-tu à 3 h du matin ?")},
	{id: "need-to-talk", category: "internet", text: l("What's the best reply to \"we need to talk\"?", "Quelle est la meilleure réponse à « Il faut qu'on parle » ?")},
	{id: "first-app", category: "internet", text: l("What's the first app you open in the morning, and why?", "Quelle est la première appli que tu ouvres le matin, et pourquoi ?")},
	{id: "livestream", category: "internet", text: l("What would you livestream if you had a million followers?", "Que diffuserais-tu en direct si tu avais un million d'abonnés ?")},
	{id: "family-chat", category: "internet", edgy: true, text: l("What's the worst thing to accidentally send to the family group chat?", "Quelle est la pire chose à envoyer par erreur dans le groupe de la famille ?")},
	{id: "password-hint", category: "internet", text: l("What's your password hint?", "Quel est l'indice de ton mot de passe ?")},
	{id: "life-hack", category: "internet", text: l("What's the most useful life hack you know?", "Quelle est l'astuce la plus utile que tu connaisses ?")},
	{id: "three-words", category: "internet", text: l("How would you describe yourself in three words?", "Comment te décrirais-tu en trois mots ?")},
	{id: "phone-wallpaper", category: "internet", text: l("What's on your phone's lock screen, and why?", "Qu'y a-t-il sur l'écran de verrouillage de ton téléphone, et pourquoi ?")},
	{id: "unsubscribe", category: "internet", text: l("What's something you'd unsubscribe from in real life?", "De quoi te désabonnerais-tu dans la vraie vie ?")},
}

// fallbackAnswers stand in for a player who never answered. They are written
// to be harmless on their own and dreadful in the wrong context, which is the
// whole game; and they still earn their author the victim's points.
var fallbackAnswers = []localized{
	l("I'd do it again.", "Je le referais."),
	l("Honestly? Every single day.", "Franchement ? Tous les jours."),
	l("It's not what it looks like.", "Ce n'est pas ce que vous croyez."),
	l("My mum says it's normal.", "Ma mère dit que c'est normal."),
	l("No comment.", "Sans commentaire."),
	l("That's between me and the raccoons.", "Ça reste entre moi et les ratons laveurs."),
	l("Only on weekends.", "Seulement le week-end."),
	l("I've been practising for years.", "Je m'entraîne depuis des années."),
	l("Nobody has to know.", "Personne n'a besoin de savoir."),
	l("It was worth it.", "Ça en valait la peine."),
	l("I regret nothing.", "Je ne regrette rien."),
	l("Please talk to my lawyer.", "Voyez ça avec mon avocat."),
}
