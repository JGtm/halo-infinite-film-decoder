-- synthese.sql : lit les TSV de mesure-jordan et une COPIE de la base partagee, et compare onze facons de compter les touches.
-- Lancement : duckdb -c ".read synthese.sql"   (depuis n'importe quel dossier ; les chemins ci-dessous sont a editer)
--
-- VARIABLE 1 : dossier des TSV (un <short8>.tsv par film), avec des barres obliques.
SET VARIABLE chemin_tsv = '/chemin/vers/les/tsv';
-- VARIABLE 2 : chemin de la COPIE de la base partagee. DuckDB n'accepte qu'un litteral apres ATTACH (ni variable ni parametre) :
-- le chemin se pose sur la ligne ATTACH qui suit. Ne jamais pointer la base de production : toujours une copie, ouverte en lecture seule.
ATTACH '/chemin/vers/la/copie/shared_matches_v2.duckdb' AS partage (READ_ONLY);

-- Variantes comparees (colonnes de joueur) : actuelle = touches_actuelle (regle servie par le document de rejeu, coefficients compris) ;
-- degats_bruts = un enregistrement de degat = une touche ; jordan = methode du contributeur (Disrupteur ; ailleurs la regle actuelle) ;
-- unifiee = regle unique sur toutes les armes (un couple distinct tir/victime) ; impact = une touche par impact (objet responsable et victime, chaine de 2 s ; sinon instant, victime et effet), sans tir.
-- proj_sans_arcs, proj_avec_arcs, proj_par_effet = regles physiques du Disrupteur, du Fusil electrique et du Ravageur (replay/mesure_projectile.go) ; ailleurs la regle actuelle.
-- proj_veh = proj_avec_arcs plus les touches sur vehicule (une par instant et vehicule) ; proj_veh_obj = plus les objets ; proj_effet_veh = proj_par_effet plus les vehicules.
-- Un joueur est retenu si l'API compte au moins 30 tirs et que le film en compte au moins un.
-- Precision = touches / tirs (film), shots_hit / shots_fired (API). « A 3 pts » : ecart absolu de precision <= 3 points.

CREATE OR REPLACE TEMP TABLE film AS
SELECT match_id,
       regexp_replace(xuid, '[^0-9]', '', 'g') AS xuid,   -- meme normalisation que diag-precision-film (chiffres seuls)
       arme, arme_nom, tirs_film, touches_actuelle, degats_bruts, touches_jordan, jordan_applique, touches_unifiee,
       rattaches_sans_ambiguite, rattaches_ambigus, non_rattaches, suffisant, ignores_vehicule_objet, non_rattaches_heritables, touches_impact,
       touches_projectile_sans_arcs, touches_projectile_avec_arcs, touches_projectile_par_effet, projectile_applique,
       touches_projectile_vehicules, touches_projectile_objets
FROM read_csv(getvariable('chemin_tsv') || '/*.tsv', delim = '\t', header = true,
     types = {'match_id': 'VARCHAR', 'xuid': 'VARCHAR', 'arme': 'VARCHAR', 'arme_nom': 'VARCHAR', 'tirs_film': 'BIGINT',
              'touches_actuelle': 'DOUBLE', 'degats_bruts': 'BIGINT', 'touches_jordan': 'DOUBLE', 'jordan_applique': 'INTEGER',
              'touches_unifiee': 'BIGINT', 'rattaches_sans_ambiguite': 'BIGINT', 'rattaches_ambigus': 'BIGINT',
              'non_rattaches': 'BIGINT', 'suffisant': 'INTEGER', 'ignores_vehicule_objet': 'BIGINT',
              'non_rattaches_heritables': 'BIGINT', 'touches_impact': 'BIGINT',
              'touches_projectile_sans_arcs': 'DOUBLE', 'touches_projectile_avec_arcs': 'DOUBLE',
              'touches_projectile_par_effet': 'DOUBLE', 'projectile_applique': 'INTEGER',
              'touches_projectile_vehicules': 'BIGINT', 'touches_projectile_objets': 'BIGINT'});

CREATE OR REPLACE TEMP TABLE api AS
SELECT match_id, regexp_replace(CAST(xuid AS VARCHAR), '[^0-9]', '', 'g') AS xuid,
       COALESCE(shots_fired, 0) AS fired, COALESCE(shots_hit, 0) AS hit
FROM partage.match_participants;

CREATE OR REPLACE TEMP TABLE mode AS
SELECT match_id,
       CASE WHEN lower(COALESCE(pair_name, '')) LIKE '%fiesta%' THEN 'fiesta' ELSE 'classique' END AS famille
FROM partage.match_registry;

-- une ligne par (match, joueur)
CREATE OR REPLACE TEMP TABLE joueur AS
SELECT f.match_id, f.xuid, m.famille, a.fired, a.hit,
       sum(f.tirs_film) AS tirs, max(f.suffisant) AS suffisant,
       sum(f.touches_actuelle) AS t_actuelle, sum(f.degats_bruts) AS t_degats_bruts,
       sum(f.touches_jordan) AS t_jordan, sum(f.touches_unifiee) AS t_unifiee, sum(f.touches_impact) AS t_impact,
       sum(f.touches_projectile_sans_arcs) AS t_proj_sans_arcs, sum(f.touches_projectile_avec_arcs) AS t_proj_avec_arcs,
       sum(f.touches_projectile_par_effet) AS t_proj_par_effet, sum(f.touches_projectile_vehicules) AS t_proj_veh,
       sum(f.touches_projectile_objets) AS t_proj_obj
FROM film f
JOIN api a USING (match_id, xuid)
JOIN mode m USING (match_id)
GROUP BY f.match_id, f.xuid, m.famille, a.fired, a.hit
HAVING a.fired >= 30 AND sum(f.tirs_film) > 0;

-- les lignes (joueur, arme) des joueurs retenus
CREATE OR REPLACE TEMP TABLE lignes AS
SELECT f.*, j.famille, j.fired, j.hit, j.tirs, j.t_actuelle
FROM film f JOIN joueur j USING (match_id, xuid);

SELECT 'joueurs retenus' AS info, count(*) AS n, count(*) FILTER (WHERE famille = 'fiesta') AS fiesta,
       count(*) FILTER (WHERE famille = 'classique') AS classique, count(*) FILTER (WHERE suffisant = 1) AS lecture_suffisante
FROM joueur;

-- ===== TABLEAU A : par famille et par variante, tous joueurs puis lecture suffisante seulement =====
.print '== A : part des joueurs a 3 points ou moins de l API, et ecart absolu median (points) =='
WITH v AS (
  SELECT j.famille, j.suffisant, x.variante,
         abs(100.0 * x.touches / j.tirs - 100.0 * j.hit / j.fired) AS ecart,
         (100.0 * x.touches / j.tirs - 100.0 * j.hit / j.fired) AS ecart_signe
  FROM joueur j, LATERAL (VALUES ('actuelle', j.t_actuelle), ('degats_bruts', j.t_degats_bruts), ('jordan', j.t_jordan),
                                 ('unifiee', j.t_unifiee), ('impact', j.t_impact), ('proj_sans_arcs', j.t_proj_sans_arcs),
                                 ('proj_avec_arcs', j.t_proj_avec_arcs), ('proj_par_effet', j.t_proj_par_effet),
                                 ('proj_veh', j.t_proj_avec_arcs + j.t_proj_veh), ('proj_veh_obj', j.t_proj_avec_arcs + j.t_proj_veh + j.t_proj_obj),
                                 ('proj_effet_veh', j.t_proj_par_effet + j.t_proj_veh)) x(variante, touches)
), l AS (
  SELECT famille, 'tous joueurs' AS lecture, variante, ecart, ecart_signe FROM v
  UNION ALL
  SELECT famille, 'lecture suffisante', variante, ecart, ecart_signe FROM v WHERE suffisant = 1
)
SELECT famille, lecture, variante, count(*) AS joueurs,
       round(100.0 * avg((ecart <= 3.0)::INTEGER), 1) AS pct_a_3_pts,
       round(median(ecart), 2) AS ecart_median_abs, round(median(ecart_signe), 2) AS ecart_median_signe
FROM l GROUP BY famille, lecture, variante
ORDER BY famille, lecture DESC, array_position(['actuelle', 'degats_bruts', 'jordan', 'unifiee', 'impact', 'proj_sans_arcs', 'proj_avec_arcs', 'proj_par_effet', 'proj_veh', 'proj_veh_obj', 'proj_effet_veh'], variante);

-- ===== TABLEAU B : par arme W (au moins 20 % des tirs film du joueur) ; les autres armes gardent touches_actuelle =====
.print '== B : par arme, la variante ne change que cette arme (joueurs dont elle fait >= 20 % des tirs film) =='
CREATE OR REPLACE TEMP TABLE par_arme AS
SELECT g.famille, g.arme, g.arme_nom, x.variante,
       abs(100.0 * (g.t_actuelle - g.touches_actuelle + x.touches) / g.tirs - 100.0 * g.hit / g.fired) AS ecart,
       (100.0 * (g.t_actuelle - g.touches_actuelle + x.touches) / g.tirs - 100.0 * g.hit / g.fired) AS ecart_signe
FROM lignes g, LATERAL (VALUES ('actuelle', g.touches_actuelle), ('degats_bruts', CAST(g.degats_bruts AS DOUBLE)),
                               ('jordan', g.touches_jordan), ('unifiee', CAST(g.touches_unifiee AS DOUBLE)), ('impact', CAST(g.touches_impact AS DOUBLE)),
                               ('proj_sans_arcs', g.touches_projectile_sans_arcs), ('proj_avec_arcs', g.touches_projectile_avec_arcs),
                               ('proj_par_effet', g.touches_projectile_par_effet),
                               ('proj_veh', g.touches_projectile_avec_arcs + g.touches_projectile_vehicules),
                               ('proj_veh_obj', g.touches_projectile_avec_arcs + g.touches_projectile_vehicules + g.touches_projectile_objets),
                               ('proj_effet_veh', g.touches_projectile_par_effet + g.touches_projectile_vehicules)) x(variante, touches)
WHERE g.tirs_film > 0 AND g.tirs_film >= 0.2 * g.tirs;

-- armes a montrer : les six groupes ajustes et le Cremateur (par tag, le nom du catalogue pouvant manquer), puis toutes celles qui
-- ont au moins 10 joueurs. Tags : Disrupteur 84bd29ed ; fusil electrique 9387a8b9 et 1a22fee6 ; rayon (Sentinel Beam) a0955e9e ;
-- Ravageur c30d87c7 ; Marteau 841ac5e5 ; Cremateur 230447b1.
CREATE OR REPLACE TEMP TABLE armes_visibles AS
SELECT arme, any_value(arme_nom) FILTER (WHERE arme_nom IS NOT NULL AND arme_nom <> '') AS nom, count(DISTINCT match_id || xuid) AS joueurs
FROM (SELECT arme, arme_nom, match_id, xuid FROM lignes WHERE tirs_film > 0 AND tirs_film >= 0.2 * tirs)
GROUP BY arme
HAVING count(DISTINCT match_id || xuid) >= 10
    OR arme IN ('84bd29ed', '9387a8b9', '1a22fee6', 'a0955e9e', 'c30d87c7', '841ac5e5', '230447b1');

SELECT coalesce(p.famille, 'toutes') AS famille, p.arme, coalesce(any_value(av.nom), '') AS arme_nom, p.variante,
       count(*) AS joueurs, round(100.0 * avg((p.ecart <= 3.0)::INTEGER), 1) AS pct_a_3_pts,
       round(median(p.ecart), 2) AS ecart_median_abs, round(median(p.ecart_signe), 2) AS ecart_median_signe
FROM par_arme p JOIN armes_visibles av USING (arme)
GROUP BY GROUPING SETS ((p.famille, p.arme, p.variante), (p.arme, p.variante))
ORDER BY p.arme, famille, array_position(['actuelle', 'degats_bruts', 'jordan', 'unifiee', 'impact', 'proj_sans_arcs', 'proj_avec_arcs', 'proj_par_effet', 'proj_veh', 'proj_veh_obj', 'proj_effet_veh'], p.variante);

-- ===== TABLEAU C : taux de rattachement par arme (regle unifiee, sur tous les films lus, joueurs retenus ou non) =====
.print '== C : rattachement des degats aux tirs, par arme =='
SELECT arme, coalesce(any_value(arme_nom) FILTER (WHERE arme_nom <> ''), '') AS arme_nom,
       sum(rattaches_sans_ambiguite) AS sans_ambiguite, sum(rattaches_ambigus) AS ambigus, sum(non_rattaches) AS non_rattaches,
       sum(rattaches_sans_ambiguite + rattaches_ambigus + non_rattaches) AS degats,
       round(100.0 * sum(rattaches_sans_ambiguite) / nullif(sum(rattaches_sans_ambiguite + rattaches_ambigus), 0), 1)
         AS pct_sans_ambiguite_parmi_rattaches,
       round(100.0 * sum(rattaches_sans_ambiguite) / nullif(sum(rattaches_sans_ambiguite + rattaches_ambigus + non_rattaches), 0), 1)
         AS pct_sans_ambiguite_du_total,
       round(100.0 * sum(rattaches_sans_ambiguite + rattaches_ambigus)
             / nullif(sum(rattaches_sans_ambiguite + rattaches_ambigus + non_rattaches), 0), 1) AS pct_rattaches,
       sum(non_rattaches_heritables) AS non_rattaches_heritables, sum(ignores_vehicule_objet) AS ignores_vehicule_objet
FROM film
GROUP BY arme
HAVING sum(rattaches_sans_ambiguite + rattaches_ambigus + non_rattaches) > 0
ORDER BY degats DESC;
