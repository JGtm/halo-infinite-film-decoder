package replay

// golden_canaux_attendus_test.go — CE QUE LES SIX CANAUX FIGES RENDENT, BUILD PAR BUILD.
//
// Chaque entree dit les lectures du canal et ce que le document en publie. Ces nombres se REMESURENT avec les fichiers
// (`go test ./replay/ -run 'TestGolden(Repliques|Gestes|Vitalites|Collages|Apparence|CommandesTenues)Fige' -v`), jamais a la main.

// attendusRepliques : lectures (repliques et annonces), puis `chatter` et `announcements` publies.
var attendusRepliques = map[string]attenduCanal{
	"000d5950": {371, [2]int{235, 105}}, "a521164d": {0, [2]int{0, 0}}, "60ae07c4": {0, [2]int{0, 0}},
	"11de8353": {673, [2]int{433, 159}}, "111fa685": {743, [2]int{431, 234}}, "e5adf7b2": {849, [2]int{496, 244}},
	"bcb6d393": {382, [2]int{165, 141}}, "fb1a1a72": {956, [2]int{418, 362}},
}

// attendusGestes : lectures, puis `coverage.gestures.read` et `.published`. Les gestes se publient sur tout film (v1.7.0, plus de
// porte de cadence) ; l ecart entre les deux est celui des copies, des gestes sans joueur et de ceux hors de l axe des frames.
var attendusGestes = map[string]attenduCanal{
	"000d5950": {126, [2]int{126, 126}}, "a521164d": {0, [2]int{0, 0}}, "60ae07c4": {0, [2]int{0, 0}},
	"11de8353": {253, [2]int{253, 250}}, "111fa685": {261, [2]int{261, 259}}, "e5adf7b2": {235, [2]int{235, 235}},
	"bcb6d393": {78, [2]int{78, 77}}, "fb1a1a72": {240, [2]int{240, 240}},
}

// attendusVitalites : lectures, puis `vitals` publie.
var attendusVitalites = map[string]attenduCanal{
	"000d5950": {3447, [2]int{1541, 0}}, "a521164d": {3122, [2]int{1673, 0}}, "60ae07c4": {6552, [2]int{2188, 0}},
	"11de8353": {6200, [2]int{2567, 0}}, "111fa685": {7623, [2]int{3122, 0}}, "e5adf7b2": {7642, [2]int{2969, 0}},
	"bcb6d393": {2600, [2]int{1214, 0}}, "fb1a1a72": {6489, [2]int{3113, 0}},
}

// attendusCollages : lectures, puis `attachments` publie.
var attendusCollages = map[string]attenduCanal{
	"000d5950": {105, [2]int{84, 0}}, "a521164d": {5, [2]int{5, 0}}, "60ae07c4": {2, [2]int{2, 0}},
	"11de8353": {166, [2]int{158, 0}}, "111fa685": {381, [2]int{380, 0}}, "e5adf7b2": {346, [2]int{336, 0}},
	"bcb6d393": {53, [2]int{53, 0}}, "fb1a1a72": {5, [2]int{3, 0}},
}

// attendusApparence : apparences lues, puis entrees du roster qui portent `appearance`.
var attendusApparence = map[string]attenduCanal{
	"000d5950": {8, [2]int{8, 0}}, "a521164d": {28, [2]int{28, 0}}, "60ae07c4": {8, [2]int{8, 0}},
	"11de8353": {28, [2]int{28, 0}}, "111fa685": {25, [2]int{25, 0}}, "e5adf7b2": {28, [2]int{28, 0}},
	"bcb6d393": {11, [2]int{11, 0}}, "fb1a1a72": {8, [2]int{8, 0}},
}

// attendusCommandesTenues : commandes tenues lues, puis le pas des entrees (`coverage.stances.control.stepUs`, microsecondes)
// et `coverage.stances.control.published`.
var attendusCommandesTenues = map[string]attenduCanal{
	"000d5950": {1465, [2]int{16679, 955}}, "a521164d": {1, [2]int{0, 1}}, "60ae07c4": {2500, [2]int{16678, 1148}},
	"11de8353": {3449, [2]int{33372, 1708}}, "111fa685": {4096, [2]int{33393, 1838}}, "e5adf7b2": {3748, [2]int{33360, 1961}},
	"bcb6d393": {1034, [2]int{16678, 568}}, "fb1a1a72": {1600, [2]int{16672, 1002}},
}
