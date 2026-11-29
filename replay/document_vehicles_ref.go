package replay

// document_vehicles_ref.go : la cle d une vie de vehicule, sortie de document_vehicles.go (plafond de 500 lignes).

// VehicleLifeRef designe UNE vie de vehicule : `(slot, gen)`, la seule cle d une vie (cf.
// `VehicleTrack`).
type VehicleLifeRef struct {
	Slot uint32 `json:"slot"`
	Gen  uint32 `json:"gen"`
}
