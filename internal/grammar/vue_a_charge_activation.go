package grammar

// vue_a_charge_activation.go — LA CHARGE DU GENRE 30, `biped_equipment_activation`.
//
// La charge est lue par `0x142f16ad8` (descripteur `0x144724d80`). Elle ne se lit que sur un build dont le profil l'etablit
// ([profile.EcritureDuBuild.ActivationDEquipementLue]) : les deux largeurs que le lecteur ne montre pas (la poignee gardee, la position)
// ne sont pas dans la bibliotheque libfilmshell, qui nomme le genre sans porter sa charge. Elles se prouvent par la fermeture au bit
// des trames sur les films du build. Rien n'en est garde : la lecture laisse seulement lire la suite de la liste de la trame.

// activationModeAvecLancer est la valeur du champ de deux bits (+0x14) dont la charge porte le drapeau de cible (+0x20).
const activationModeAvecLancer = 3

// chargeActivationDEquipement porte `0x142f16ad8` dans son ordre : une poignee de 32 bits sous garde (+0x00), le nom de variante de 32 bits
// (+0x08), le champ de deux bits (+0x14), quatorze bits quantifies (+0x10), un drapeau (+0x16) puis, a zero, trois bits (+0x17), deux champs de
// quatre bits (+0x0c, +0x15) ; pour le mode 3 seulement, un drapeau de cible (+0x20) et la cible ([lireCibleDActivation]) ; enfin un drapeau
// et, a un, trois fois seize bits (+0x38, une position).
func chargeActivationDEquipement(br *Lecteur) bool {
	if br.ReadBit() {
		br.Skip(32) // +0x00, la poignee
	}
	br.Skip(32)            // +0x08, le nom de variante
	mode := br.ReadBits(2) // +0x14
	br.Skip(14)            // +0x10
	if !br.ReadBit() {     // +0x16
		br.Skip(3) // +0x17
	}
	br.Skip(4 + 4)                                        // +0x0c, +0x15
	if mode == activationModeAvecLancer && br.ReadBit() { // +0x20
		lireCibleDActivation(br)
	}
	if br.ReadBit() {
		br.Skip(3 * 16) // +0x38
	}
	return true
}

// lireCibleDActivation lit la cible du mode 3 : le genre de deux bits de `FUN_1407f0278` et sa poignee comme [consume140c9e990] la lit (genre 1 :
// poignee de categorie 1, sonde, puis R(1)[R(6)] ; genre 2 : poignee de categorie 2), puis le vecteur en `+0x2c` comme [consume140c9e738] avec
// l'etat de record 1 (un bit de vecteur nul, sinon une direction de 20 bits et une grandeur de 14 bits).
func lireCibleDActivation(br *Lecteur) {
	consume140c9e990(br)
	consume140c9e738(br, true)
}
