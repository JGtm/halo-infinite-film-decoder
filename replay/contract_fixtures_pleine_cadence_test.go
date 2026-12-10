package replay

// contract_fixtures_pleine_cadence_test.go — LA COUPE DE LA PLEINE CADENCE DES FIXTURES DE CONTRAT.
//
// Les points de piste des fixtures PAR BUILD sont coupes a 500 ms depuis septembre
// ([amincirPistes]) ; la pleine cadence (`tracks[].fullRate`, `projectiles[].fullRate`,
// `groundWeapons[].flight.fullRate`) est apparue en novembre et la coupe des points ne la touchait pas :
// elle faisait a elle seule l'essentiel du poids du jeu. Decision de l'utilisateur du 2026-12-10 : la
// meme coupe de 500 ms s'applique a ces series, sur les sept fixtures par build ; `000d5950` reste
// intacte. Le pas est DECLARE dans le manifeste (`fullRateStrideMS`, 0 = serie intacte).
//
// LA COUPE VIT ICI, DANS LA CUISSON DES FIXTURES, JAMAIS DANS LE PRODUCTEUR DU DOCUMENT : la sortie
// publiee du decodeur ne change pas, les goldens d'assemblage non plus.

// contractFixturesFullRateStrideMS : l'ecart de temps garde entre deux echantillons d'une serie a pleine
// cadence, dans les fixtures PAR BUILD. Meme valeur que [contractFixturesStrideMS], en gardant une seule
// decision a deux endroits.
const contractFixturesFullRateStrideMS int64 = contractFixturesStrideMS

// gardeParTemps rend, pour une colonne de temps ABSOLUS en ms (croissante), les indices gardes : le premier,
// le dernier, tout indice de `obligatoires`, et tout echantillon distant d'au moins `pasMS` du dernier garde.
func gardeParTemps(t []int64, pasMS int64, obligatoires map[int]bool) []int {
	var idx []int
	var dernier int64
	for i, v := range t {
		if i == 0 || i == len(t)-1 || obligatoires[i] || v-dernier >= pasMS {
			idx = append(idx, i)
			dernier = v
		}
	}
	return idx
}

// absolu decode une colonne differentielle (premiere valeur absolue, puis des ecarts).
func absolu[T int32 | int64](d []T) []T {
	out := make([]T, len(d))
	var cumul T
	for i, v := range d {
		cumul += v
		out[i] = cumul
	}
	return out
}

// differentiel reencode les valeurs `v` retenues aux indices `idx` en colonne differentielle.
func differentiel[T int32 | int64](v []T, idx []int) []T {
	out := make([]T, len(idx))
	var prec T
	for k, i := range idx {
		out[k] = v[i] - prec
		prec = v[i]
	}
	return out
}

// amincirPositions coupe les colonnes t, x, y, z d'une serie de positions et renumerote les indices de
// lacune `gaps`, qui sont des echantillons OBLIGATOIRES : une lacune est un silence de replication que le
// lecteur ne doit pas interpoler, la perdre changerait le sens de la serie.
func amincirPositions(t []int64, x, y, z []int32, gaps []int) (nt []int64, nx, ny, nz []int32, ngaps []int) {
	abs := absolu(t)
	oblig := make(map[int]bool, len(gaps))
	for _, g := range gaps {
		oblig[g] = true
	}
	idx := gardeParTemps(abs, contractFixturesFullRateStrideMS, oblig)
	nt = differentiel(abs, idx)
	ax, ay, az := absolu(x), absolu(y), absolu(z)
	nx, ny, nz = differentiel(ax, idx), differentiel(ay, idx), differentiel(az, idx)
	for k, i := range idx {
		if oblig[i] {
			ngaps = append(ngaps, k)
		}
	}
	return nt, nx, ny, nz, ngaps
}

// amincirPleineCadencePiste coupe la serie de positions ET la serie de visees (colonnes aimT, h, p, qui ont
// leur propre temps) d'une vie ; rend une copie, jamais la serie du document.
func amincirPleineCadencePiste(f *FullRateTrack) *FullRateTrack {
	if f == nil {
		return nil
	}
	out := *f
	out.T, out.X, out.Y, out.Z, out.Gaps = amincirPositions(f.T, f.X, f.Y, f.Z, f.Gaps)
	if len(f.AimT) > 0 {
		abs := absolu(f.AimT)
		idx := gardeParTemps(abs, contractFixturesFullRateStrideMS, nil)
		out.AimT = differentiel(abs, idx)
		out.H = differentiel(absolu(f.H), idx)
		out.P = differentiel(absolu(f.P), idx)
	}
	return &out
}

// amincirPleineCadenceVol coupe la serie d'un vol (projectile ou arme au sol) ; rend une copie.
func amincirPleineCadenceVol(f *FullRateFlight) *FullRateFlight {
	if f == nil {
		return nil
	}
	nt, nx, ny, nz, _ := amincirPositions(f.T, f.X, f.Y, f.Z, nil)
	return &FullRateFlight{T: nt, X: nx, Y: ny, Z: nz}
}

// amincirPleineCadence coupe toutes les series a pleine cadence du document ; `pasMS` <= 0 laisse le
// document intact. Les tableaux du document ne sont jamais modifies sur place.
func amincirPleineCadence(doc ReplayDocument, pasMS int) ReplayDocument {
	if pasMS <= 0 {
		return doc
	}
	tracks := make([]Track, len(doc.Tracks))
	copy(tracks, doc.Tracks)
	for i := range tracks {
		tracks[i].FullRate = amincirPleineCadencePiste(tracks[i].FullRate)
	}
	doc.Tracks = tracks
	projs := make([]Projectile, len(doc.Projectiles))
	copy(projs, doc.Projectiles)
	for i := range projs {
		projs[i].FullRate = amincirPleineCadenceVol(projs[i].FullRate)
	}
	doc.Projectiles = projs
	gw := make([]GroundWeapon, len(doc.GroundWeapons))
	copy(gw, doc.GroundWeapons)
	for i := range gw {
		if gw[i].Flight == nil {
			continue
		}
		vol := *gw[i].Flight
		vol.FullRate = amincirPleineCadenceVol(vol.FullRate)
		gw[i].Flight = &vol
	}
	doc.GroundWeapons = gw
	return doc
}
