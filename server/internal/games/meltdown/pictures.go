package meltdown

// The picture round's catalogue. Each picture is drawn by the client: a sky
// and ground colour and a few large emoji placed on them, so every one is
// original, weighs nothing, and needs no image hosting. pb.Picture also has a
// url, for when real photos are added: a picture with one is shown as that
// image instead.
//
// Rules for adding one:
//   - An everyday scene with one odd thing about it. The caption is the joke;
//     the picture only has to be open to the wrong reading.
//   - Emoji from Unicode 13 or older, so every phone has them.
//   - Positions and sizes are percentages: x and size of the width, y of the
//     height (the picture is 4:3). x and y place the emoji's centre.
//   - alt says what is in it, for screen readers.

var pictureList = []picture{
	{id: "cat-chair", sky: "#cfe3f5", ground: "#7d8b9a", alt: l("A cat sitting in an office chair beside a briefcase", "Un chat assis dans un fauteuil de bureau à côté d'une mallette"),
		stickers: []sticker{st("💺", 48, 66, 34), st("🐈", 48, 46, 26), st("💼", 78, 80, 16)}},
	{id: "dog-shades", sky: "#ffd36e", ground: "#f29f4c", alt: l("A dog in sunglasses in the sun", "Un chien à lunettes de soleil en plein soleil"),
		stickers: []sticker{st("🐕", 48, 62, 44), st("🕶️", 40, 46, 16), st("☀️", 86, 16, 14)}},
	{id: "lone-cart", sky: "#9fb4c7", ground: "#5c6670", alt: l("A lone shopping trolley in an empty car park, in the rain", "Un caddie abandonné sur un parking vide, sous la pluie"),
		stickers: []sticker{st("🛒", 44, 64, 34), st("🌧️", 76, 16, 16)}},
	{id: "pigeon-statue", sky: "#d9e6f2", ground: "#a7b0b8", alt: l("A pigeon perched on top of a stone statue's head", "Un pigeon perché sur la tête d'une statue de pierre"),
		stickers: []sticker{st("🗿", 50, 60, 44), st("🐦", 54, 20, 14)}},
	{id: "duck-bath", sky: "#e3f6fb", ground: "#8fd3e8", alt: l("A duck sitting in a bathtub", "Un canard assis dans une baignoire"),
		stickers: []sticker{st("🛁", 50, 64, 50), st("🦆", 40, 46, 16)}},
	{id: "cactus-hug", sky: "#ffe1b5", ground: "#e0a96d", alt: l("A man in a suit standing very close to a cactus", "Un homme en costume tout contre un cactus"),
		stickers: []sticker{st("🤵", 36, 58, 32), st("🌵", 58, 58, 38)}},
	{id: "toast-fire", sky: "#ffd7c2", ground: "#c96b47", alt: l("A slice of bread on fire", "Une tranche de pain en feu"),
		stickers: []sticker{st("🍞", 50, 64, 34), st("🔥", 50, 34, 26)}},
	{id: "raccoon-bin", sky: "#2b2d42", ground: "#4b4e6d", alt: l("A raccoon by a bin at night with a slice of pizza", "Un raton laveur près d'une poubelle la nuit, avec une part de pizza"),
		stickers: []sticker{st("🗑️", 70, 64, 30), st("🦝", 38, 62, 30), st("🍕", 20, 78, 14), st("🌙", 86, 14, 12)}},
	{id: "forest-cone", sky: "#cde8c8", ground: "#4f7a4a", alt: l("A roadworks barrier in the middle of a forest", "Une barrière de chantier au milieu d'une forêt"),
		stickers: []sticker{st("🌲", 16, 46, 30), st("🌲", 84, 44, 32), st("🚧", 50, 68, 26)}},
	{id: "three-sheep", sky: "#d7ecff", ground: "#8cc56d", alt: l("Three sheep standing in a row, staring", "Trois moutons alignés qui fixent l'objectif"),
		stickers: []sticker{st("🐑", 22, 62, 24), {glyph: "🐑", x: 50, y: 58, size: 26, flip: true}, st("🐑", 78, 62, 24)}},
	{id: "granny-skate", sky: "#ffe8f3", ground: "#b9b9c9", alt: l("A grandmother on a skateboard", "Une grand-mère sur un skateboard"),
		stickers: []sticker{st("👵", 48, 46, 32), {glyph: "🛹", x: 48, y: 80, size: 30, turn: -6}}},
	{id: "frog-crown", sky: "#3b1f5c", ground: "#7b3fa0", alt: l("A frog wearing a crown", "Une grenouille qui porte une couronne"),
		stickers: []sticker{st("🐸", 50, 60, 34), st("👑", 50, 30, 18)}},
	{id: "snowman-desert", sky: "#ffe6a3", ground: "#e8b05c", alt: l("A snowman in the desert under a blazing sun", "Un bonhomme de neige dans le désert sous un soleil de plomb"),
		stickers: []sticker{st("⛄", 44, 58, 36), st("🌵", 78, 62, 24), st("☀️", 14, 16, 18)}},
	{id: "ghost-party", sky: "#ffd1e8", ground: "#c47bb0", alt: l("A ghost at a birthday party", "Un fantôme à une fête d'anniversaire"),
		stickers: []sticker{st("👻", 38, 46, 30), st("🎂", 66, 70, 24), st("🎈", 84, 26, 16)}},
	{id: "clown-chart", sky: "#e8eef3", ground: "#9aa8b4", alt: l("A clown presenting a chart", "Un clown qui présente un graphique"),
		stickers: []sticker{st("🤡", 36, 52, 30), st("📊", 70, 50, 28)}},
	{id: "llama-airport", sky: "#bfe3ff", ground: "#9aa4ad", alt: l("A llama with a suitcase at the airport", "Un lama avec une valise à l'aéroport"),
		stickers: []sticker{st("🦙", 38, 58, 36), st("🧳", 68, 74, 18), {glyph: "✈️", x: 82, y: 18, size: 16, turn: -15}}},
	{id: "pizza-bath", sky: "#fff1e0", ground: "#ffd0a1", alt: l("A slice of pizza in a bathtub", "Une part de pizza dans une baignoire"),
		stickers: []sticker{st("🛁", 50, 66, 48), {glyph: "🍕", x: 50, y: 44, size: 22, turn: 20}}},
	{id: "shark-pool", sky: "#b8f0ff", ground: "#3fc1e0", alt: l("A shark in a swimming pool with a swimmer", "Un requin dans une piscine avec un nageur"),
		stickers: []sticker{st("🦈", 54, 62, 40), st("🏊", 20, 40, 16)}},
	{id: "sad-robot", sky: "#c9d1d9", ground: "#6f7b87", alt: l("A robot with a single tear", "Un robot avec une larme"),
		stickers: []sticker{st("🤖", 50, 52, 40), st("💧", 64, 50, 8)}},
	{id: "octopus-car", sky: "#bde0fe", ground: "#6c757d", alt: l("An octopus on top of a car", "Une pieuvre sur le toit d'une voiture"),
		stickers: []sticker{st("🚗", 50, 70, 46), st("🐙", 50, 38, 26)}},
	{id: "alien-fuel", sky: "#20124d", ground: "#3d2a6b", alt: l("An alien at a petrol station at night", "Un extraterrestre à une station-service la nuit"),
		stickers: []sticker{st("⛽", 70, 60, 30), st("👽", 34, 58, 30), st("⭐", 14, 14, 8), st("⭐", 88, 22, 6)}},
	{id: "banana-frame", sky: "#f5f0e6", ground: "#d8cbb3", alt: l("A banana in a gallery frame", "Une banane dans un cadre de musée"),
		stickers: []sticker{st("🖼️", 50, 50, 52), {glyph: "🍌", x: 50, y: 50, size: 18, turn: -20}}},
	{id: "horse-sofa", sky: "#ffe9c7", ground: "#c79a6b", alt: l("A horse on a sofa watching television", "Un cheval sur un canapé devant la télé"),
		stickers: []sticker{st("🛋️", 52, 70, 40), st("🐴", 42, 46, 28), st("📺", 86, 56, 18)}},
	{id: "vampire-beach", sky: "#9ee7ff", ground: "#ffe3a3", alt: l("A vampire on a sunny beach under a parasol", "Un vampire à la plage, sous un parasol, en plein soleil"),
		stickers: []sticker{st("🧛", 38, 56, 30), st("⛱️", 70, 52, 30), st("☀️", 88, 14, 14)}},
	{id: "baby-briefcase", sky: "#e6f0ff", ground: "#a9b8cc", alt: l("A baby with a briefcase", "Un bébé avec une mallette"),
		stickers: []sticker{st("👶", 44, 52, 34), st("💼", 72, 72, 20)}},
	{id: "trophy-bin", sky: "#d9d9d9", ground: "#7a7a7a", alt: l("A trophy sticking out of a bin", "Un trophée qui dépasse d'une poubelle"),
		stickers: []sticker{st("🗑️", 50, 66, 40), {glyph: "🏆", x: 52, y: 36, size: 22, turn: 12}}},
	{id: "chicken-night", sky: "#1d2b53", ground: "#3a3a3a", alt: l("A chicken at a traffic light at night", "Une poule devant un feu rouge, la nuit"),
		stickers: []sticker{st("🐔", 52, 64, 28), st("🌙", 82, 16, 12), st("🚦", 18, 48, 20)}},
	{id: "bear-spring", sky: "#ffe0d1", ground: "#b56b50", alt: l("A bear relaxing in a hot spring", "Un ours qui se détend dans une source chaude"),
		stickers: []sticker{st("♨️", 50, 72, 36), st("🐻", 50, 44, 28)}},
	{id: "sloth-rocket", sky: "#0b1d3a", ground: "#1e3a5f", alt: l("A sloth riding a rocket", "Un paresseux à cheval sur une fusée"),
		stickers: []sticker{st("🚀", 52, 52, 46), st("🦥", 40, 46, 20), st("⭐", 14, 18, 8), st("⭐", 86, 76, 6)}},
	{id: "lobster-dinner", sky: "#3a0d0d", ground: "#6b1e1e", alt: l("A lobster at a candlelit dinner with a glass of wine", "Un homard à un dîner aux chandelles, avec un verre de vin"),
		stickers: []sticker{st("🦞", 38, 56, 30), st("🍷", 70, 60, 18), st("🕯️", 86, 52, 14)}},
	{id: "penguin-island", sky: "#9fe6ff", ground: "#ffd98a", alt: l("A penguin on a tropical island", "Un manchot sur une île tropicale"),
		stickers: []sticker{st("🏝️", 50, 64, 48), st("🐧", 44, 42, 20)}},
	{id: "moon-earth", sky: "#05050f", ground: "#14142b", alt: l("A smiling moon looking down at the Earth", "Une lune souriante qui regarde la Terre"),
		stickers: []sticker{st("🌝", 30, 38, 30), st("🌍", 72, 64, 22)}},
	{id: "mailbox-fire", sky: "#ffd2b0", ground: "#a35a3c", alt: l("A letterbox on fire", "Une boîte aux lettres en feu"),
		stickers: []sticker{st("📫", 50, 64, 34), st("🔥", 50, 34, 22)}},
	{id: "skull-chair", sky: "#e9e4d8", ground: "#9e9481", alt: l("A skull on a chair next to an hourglass", "Un crâne sur une chaise à côté d'un sablier"),
		stickers: []sticker{st("🪑", 50, 70, 36), st("💀", 50, 40, 22), st("⏳", 82, 72, 14)}},
	{id: "fish-bowl", sky: "#fff7d6", ground: "#e6c97a", alt: l("A tropical fish in a cereal bowl", "Un poisson tropical dans un bol de céréales"),
		stickers: []sticker{st("🥣", 50, 66, 40), st("🐠", 50, 46, 18)}},
	{id: "bee-karaoke", sky: "#2b0f3a", ground: "#5b1f6f", alt: l("A bee singing into a microphone", "Une abeille qui chante dans un micro"),
		stickers: []sticker{st("🐝", 40, 40, 22), {glyph: "🎤", x: 62, y: 62, size: 26, turn: -20}}},
}
