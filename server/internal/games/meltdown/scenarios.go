package meltdown

import "github.com/mintthiha/party-games/server/internal/games/meltdown/pb"

// The internet posts an answer can be dressed up as. Rules for adding one:
//
//   - The instruction says exactly what to write, and never asks the twister
//     to change the original words: they appear on the post as they were
//     typed.
//   - lead, when set, is the line on the post that introduces those words
//     ("A witness told reporters:"), so the post reads as a real one.
//   - The sites are made up. None imitates a real company's name or look.
//   - Platform decides how a client draws the post; it does not change the
//     rules. A new platform needs a client drawing for it, a new scenario on
//     an existing platform needs nothing but this entry.
//
// PHOTO scenarios are the picture round's; every other one is a text round's.

const (
	shortTwist = 40
	midTwist   = 60
	longTwist  = 90
)

var (
	siteChirpr    = l("Chirpr", "Chirpr")
	siteScroll    = l("The Daily Scroll", "Le Défilant")
	siteVortex    = l("VidVortex", "VidVortex")
	siteVoid      = l("AskTheVoid", "DemandeAuVide")
	siteStars     = l("StarStruck", "Étoilé")
	siteHireWire  = l("HireWire", "EmbaucheExpress")
	siteLovelorn  = l("Lovelorn", "CœurPerdu")
	siteMessages  = l("Messages", "Messages")
	siteNeighbour = l("Nosy Neighbours", "Voisins Curieux")
	siteRecipe    = l("Snaccident", "Mijotage")
	siteWiki      = l("Wikipedant", "Wikipédant")
	sitePixel     = l("Pixelgram", "Pixelgram")
)

var scenarioList = []scenario{
	// ── social ──
	{
		id: "social-hashtag", platform: pb.Platform_PLATFORM_SOCIAL, site: siteChirpr, slot: pb.TwistSlot_TWIST_SLOT_TAG,
		instruction: l("Add the hashtag that ruins everything.", "Ajoute le hashtag qui gâche tout."),
		placeholder: l("#", "#"),
		maxLength:   shortTwist,
	},
	{
		id: "social-account", platform: pb.Platform_PLATFORM_SOCIAL, site: siteChirpr, slot: pb.TwistSlot_TWIST_SLOT_AUTHOR,
		instruction: l("Name the account that posted this.", "Donne le nom du compte qui a publié ça."),
		placeholder: l("@", "@"),
		maxLength:   30,
	},
	{
		id: "social-reply", platform: pb.Platform_PLATFORM_SOCIAL, site: siteChirpr,
		kicker:      l("Replying to", "En réponse à"),
		instruction: l("Write the post they were replying to.", "Écris la publication à laquelle cette personne répondait."),
		maxLength:   longTwist,
	},

	// ── news ──
	{
		id: "news-breaking", platform: pb.Platform_PLATFORM_NEWS, site: siteScroll,
		kicker:      l("BREAKING", "DERNIÈRE MINUTE"),
		instruction: l("Write the breaking-news headline this quote ended up under.", "Écris le gros titre sous lequel cette citation a fini."),
		lead:        l("A witness told reporters:", "Un témoin a déclaré :"),
		maxLength:   longTwist,
	},
	{
		id: "news-press", platform: pb.Platform_PLATFORM_NEWS, site: siteScroll,
		kicker:      l("PRESS CONFERENCE", "CONFÉRENCE DE PRESSE"),
		instruction: l("Write the scandal they called a press conference about.", "Écris le scandale qui a forcé cette personne à donner une conférence de presse."),
		lead:        l("Asked to explain, they said:", "Priée de s'expliquer, la personne a répondu :"),
		maxLength:   longTwist,
	},
	{
		id: "news-local", platform: pb.Platform_PLATFORM_NEWS, site: siteScroll,
		kicker:      l("LOCAL NEWS", "FAITS DIVERS"),
		instruction: l("Write the headline about what just happened in your town.", "Écris le titre du fait divers qui vient de se passer près de chez toi."),
		lead:        l("A neighbour told reporters:", "Un voisin témoigne :"),
		maxLength:   longTwist,
	},

	// ── video ──
	{
		id: "video-title", platform: pb.Platform_PLATFORM_VIDEO, site: siteVortex,
		instruction: l("Write the title of the video they said this in.", "Écris le titre de la vidéo où cette phrase a été prononcée."),
		maxLength:   80,
	},
	{
		id: "video-comment", platform: pb.Platform_PLATFORM_VIDEO, site: siteVortex,
		kicker:      l("Top comment", "Meilleur commentaire"),
		instruction: l("Write the title of the video they left this comment under.", "Écris le titre de la vidéo sous laquelle ce commentaire a été laissé."),
		maxLength:   80,
	},
	{
		id: "video-live", platform: pb.Platform_PLATFORM_VIDEO, site: siteVortex,
		kicker:      l("LIVE", "EN DIRECT"),
		instruction: l("What are they live-streaming right now?", "Qu'est-ce que cette personne diffuse en direct en ce moment ?"),
		maxLength:   70,
	},

	// ── forum ──
	{
		id: "forum-question", platform: pb.Platform_PLATFORM_FORUM, site: siteVoid,
		kicker:      l("Top answer", "Meilleure réponse"),
		instruction: l("Write the question this was the top answer to.", "Écris la question dont c'est la meilleure réponse."),
		maxLength:   longTwist,
	},
	{
		id: "forum-help", platform: pb.Platform_PLATFORM_FORUM, site: siteVoid,
		kicker:      l("Advice", "Conseils"),
		instruction: l("Write the desperate cry for help this was the advice for.", "Écris l'appel au secours désespéré auquel ce conseil répondait."),
		maxLength:   longTwist,
	},

	// ── reviews ──
	{
		id: "review-product", platform: pb.Platform_PLATFORM_REVIEW, site: siteStars,
		kicker:      l("Verified purchase", "Achat vérifié"),
		instruction: l("Name the product they're reviewing.", "Nomme le produit que cette personne évalue."),
		maxLength:   midTwist, stars: 1,
	},
	{
		id: "review-place", platform: pb.Platform_PLATFORM_REVIEW, site: siteStars,
		kicker:      l("Local business", "Commerce local"),
		instruction: l("Name the business they gave five stars.", "Nomme l'établissement à qui cette personne a mis cinq étoiles."),
		maxLength:   midTwist, stars: 5,
	},

	// ── jobs ──
	{
		id: "job-reference", platform: pb.Platform_PLATFORM_JOB, site: siteHireWire,
		kicker:      l("Recommended for", "Recommandé pour le poste de"),
		instruction: l("What job are they being recommended for?", "Pour quel poste cette personne est-elle recommandée ?"),
		lead:        l("From their reference letter:", "Extrait de sa lettre de recommandation :"),
		maxLength:   midTwist,
	},
	{
		id: "job-interview", platform: pb.Platform_PLATFORM_JOB, site: siteHireWire,
		kicker:      l("Interview notes", "Notes d'entretien"),
		instruction: l("What job were they interviewing for when they said this?", "Pour quel poste cette personne passait-elle un entretien quand elle a dit ça ?"),
		lead:        l("When asked why they wanted the job:", "Interrogée sur ses motivations :"),
		maxLength:   midTwist,
	},

	// ── dating ──
	{
		id: "dating-looking", platform: pb.Platform_PLATFORM_DATING, site: siteLovelorn,
		kicker:      l("Looking for", "Recherche"),
		instruction: l("What are they looking for in a partner?", "Que recherche cette personne chez un partenaire ?"),
		lead:        l("About me", "À propos de moi"),
		maxLength:   70,
	},
	{
		id: "dating-headline", platform: pb.Platform_PLATFORM_DATING, site: siteLovelorn,
		kicker:      l("Profile headline", "Titre du profil"),
		instruction: l("Write the headline at the top of their dating profile.", "Écris le titre en haut de son profil de rencontre."),
		lead:        l("Their opening line", "Sa phrase d'accroche"),
		maxLength:   midTwist,
	},

	// ── texts ──
	{
		id: "chat-contact", platform: pb.Platform_PLATFORM_CHAT, site: siteMessages, slot: pb.TwistSlot_TWIST_SLOT_AUTHOR,
		instruction: l("Who did they send this text to? Name the contact.", "À qui ce texto a-t-il été envoyé ? Nomme le contact."),
		maxLength:   30,
	},
	{
		id: "chat-group", platform: pb.Platform_PLATFORM_CHAT, site: siteMessages,
		kicker:      l("Group chat", "Groupe"),
		instruction: l("Name the group chat this was sent to.", "Donne le nom du groupe où ce message a été envoyé."),
		maxLength:   shortTwist,
	},

	// ── neighbours ──
	{
		id: "neighbours-alert", platform: pb.Platform_PLATFORM_NEIGHBOURS, site: siteNeighbour,
		kicker:      l("Alert", "Alerte"),
		instruction: l("Write the neighbourhood alert they replied to.", "Écris l'alerte du quartier à laquelle cette personne a répondu."),
		maxLength:   longTwist,
	},
	{
		id: "neighbours-lost", platform: pb.Platform_PLATFORM_NEIGHBOURS, site: siteNeighbour,
		kicker:      l("LOST", "PERDU"),
		instruction: l("What did they lose? Be specific.", "Qu'est-ce que cette personne a perdu ? Sois précis."),
		lead:        l("Details:", "Détails :"),
		maxLength:   midTwist,
	},

	// ── recipes ──
	{
		id: "recipe-secret", platform: pb.Platform_PLATFORM_RECIPE, site: siteRecipe,
		kicker:      l("Family recipe", "Recette de famille"),
		instruction: l("Name the recipe this is the secret tip for.", "Nomme la recette dont c'est l'astuce secrète."),
		lead:        l("The chef's secret:", "L'astuce du chef :"),
		maxLength:   midTwist,
	},

	// ── encyclopedia ──
	{
		id: "wiki-article", platform: pb.Platform_PLATFORM_WIKI, site: siteWiki,
		kicker:      l("From the free encyclopedia", "L'encyclopédie libre"),
		instruction: l("Write the title of the encyclopedia article that quotes this.", "Écris le titre de l'article d'encyclopédie qui cite cette phrase."),
		lead:        l("Notable quote:", "Citation célèbre :"),
		maxLength:   midTwist,
	},

	// ── the picture round ──
	{
		id: "photo-post", platform: pb.Platform_PLATFORM_PHOTO, site: sitePixel,
		instruction: l("They just posted this photo. Write the caption.", "Cette personne vient de publier cette photo. Écris la légende."),
		maxLength:   100,
	},
	{
		id: "photo-news", platform: pb.Platform_PLATFORM_PHOTO, site: sitePixel,
		kicker:      l("BREAKING", "DERNIÈRE MINUTE"),
		instruction: l("This photo is on the front page. Write the news caption under it.", "Cette photo fait la une. Écris la légende de presse en dessous."),
		maxLength:   100,
	},
	{
		id: "photo-profile", platform: pb.Platform_PLATFORM_PHOTO, site: sitePixel,
		kicker:      l("New profile picture", "Nouvelle photo de profil"),
		instruction: l("This is their new profile picture. Write their bio.", "C'est sa nouvelle photo de profil. Écris sa bio."),
		maxLength:   100,
	},
}
