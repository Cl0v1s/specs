/* ------------------------------------------------------------------
   Le projet specs decrit par lui-meme : des faits Prolog transformes
   en diagramme BPMN.

   Chaque section contient les faits d'une operation (le diagramme),
   puis sa definition formelle (les regles), reliees par son nom :
     realise(Operation, Entree, Sortie)  ce que produit une tache
     condition(Controle, Branche)        la branche prise par un xor

   Les regles de validite d'un diagramme sont dans bpmn.pl :
     error(Erreur, X)                    X enfreint une regle BPMN
     refuse(Controle, X)                 X fait echouer un xor de controle

   Le programme Go ne dessine que les faits, il ignore les regles.
   Pour interroger le modele :  swipl bpmn.pl examples/facts.pl
   ------------------------------------------------------------------ */

:- discontiguous task/1, xor/1, dataObject/1, dataStore/1, node/1, throwEvent/1.
:- discontiguous memberOf/2, link/3, realise/3, condition/2, atome/2.
:- discontiguous refuse/2.
:- dynamic car/3.
:- table token/3, suite/2, atome/2, liste/2, queue/2, programme/2, atteint/2, execute/1.

/* un pool pour le programme, une lane par package Go (api : specs.go) */
pool(specs).
lane(api).
lane(lexer).
lane(parser).
lane(bpmn).
memberOf(specs, api).
memberOf(specs, lexer).
memberOf(specs, parser).
memberOf(specs, bpmn).

node(generate).
memberOf(api, generate).
link(generate, valider_faits, '').

/* ==== valider_faits (specs.go, Interpreter) ====
   les regles error/2 de bpmn.pl, avant toute generation */
task(valider_faits).
memberOf(api, valider_faits).
link(faits, valider_faits, '').
link(valider_faits, faits_valides, '').

realise(valider_faits, E, X) :- error(E, X).

/* ==== faits_valides (specs.go, Interpreter) ==== */
xor(faits_valides).
memberOf(api, faits_valides).
link(faits_valides, lire_faits, 'oui').
link(faits_valides, erreur, 'non').

condition(faits_valides, oui) :- \+ refuse(faits_valides, _).
condition(faits_valides, non) :- refuse(faits_valides, _).
refuse(faits_valides, X) :- error(_, X).

/* ==== lire_faits (specs.go, Generate) ====
   car(I, J, Classe) : caractere entre les positions I et J du texte */
task(lire_faits).
dataObject(faits).
memberOf(api, lire_faits).
memberOf(api, faits).
link(faits, lire_faits, '').
link(lire_faits, decouper_tokens, 'ParseString').

realise(lire_faits, I, C) :- car(I, _, C).

/* ==== decouper_tokens (lexer.go) ====
   un mot est la plus longue suite de lettres, un blanc suit son token */
task(decouper_tokens).
dataObject(tokens).
memberOf(lexer, decouper_tokens).
memberOf(lexer, tokens).
link(decouper_tokens, tokens, '').
link(decouper_tokens, empiler_token, 'Parse').

realise(decouper_tokens, I, T) :- token(I, _, T).
suite(I, J) :- car(I, J, lettre).
suite(I, K) :- suite(I, J), car(J, K, lettre).
lettre_avant(I) :- car(_, I, lettre).
lettre_apres(I) :- car(I, _, lettre).
token(I, J, mot) :- suite(I, J), \+ lettre_avant(I), \+ lettre_apres(J).
token(I, J, virgule) :- car(I, J, virgule).
token(I, J, point) :- car(I, J, point).
token(I, J, barre) :- car(I, J, barre).
token(I, J, ouvrante) :- car(I, J, ouvrante).
token(I, J, fermante) :- car(I, J, fermante).
token(I, J, implique) :- car(I, J, implique).
token(I, J, non) :- car(I, J, non).
token(I, K, T) :- token(I, J, T), car(J, K, blanc).

/* ==== empiler_token (parser.go, Parse) ====
   un token est empile de I a J, un mot devient un atome */
task(empiler_token).
memberOf(parser, empiler_token).
link(tokens, empiler_token, '').
link(empiler_token, reduire_pile, '').

realise(empiler_token, I, J) :- token(I, J, _).
atome(I, J) :- token(I, J, mot).

/* ==== reduire_pile (parser.go, match) ====
   chaque regle est une reduction, un terme complet quitte la pile */
task(reduire_pile).
dataObject(programme).
memberOf(parser, reduire_pile).
memberOf(parser, programme).
link(reduire_pile, programme, '').
link(reduire_pile, reste_tokens, '').

realise(reduire_pile, I, T) :- terme(I, _, T).
atome(I, L) :- atome(I, J), token(J, K, barre), atome(K, L).
liste(I, J) :- atome(I, J).
liste(I, L) :- liste(I, J), token(J, K, virgule), atome(K, L).
fait(I, M) :- atome(I, J), token(J, K, ouvrante), liste(K, L), token(L, M, fermante).
but(I, J) :- fait(I, J).
but(I, K) :- token(I, J, non), fait(J, K).
queue(I, K) :- token(I, J, implique), but(J, K).
queue(I, L) :- queue(I, J), token(J, K, virgule), but(K, L).
terme(I, K, fait) :- fait(I, J), token(J, K, point).
terme(I, L, regle) :- fait(I, J), queue(J, K), token(K, L, point).
terme(I, M, directive) :- token(I, J, implique), atome(J, K), liste(K, L), token(L, M, point).

/* ==== reste_tokens (parser.go, Parse) ====
   la boucle se repete tant qu'il reste du texte, puis se termine */
xor(reste_tokens).
memberOf(parser, reste_tokens).
link(reste_tokens, empiler_token, 'oui').
link(reste_tokens, pile_vide, 'non').

condition(reste_tokens, oui) :- car(_, _, _).
condition(reste_tokens, non) :- xor(reste_tokens).

/* ==== pile_vide (parser.go, Parse) ====
   le texte entier est une suite de termes, un texte vide est accepte */
xor(pile_vide).
memberOf(parser, pile_vide).
link(pile_vide, convertir_termes, 'oui').
link(pile_vide, erreur, 'non').

condition(pile_vide, oui) :- accepte(0).
condition(pile_vide, non) :- \+ accepte(0).
programme(I, J) :- terme(I, J, _).
programme(I, K) :- programme(I, J), terme(J, K, _).
car_apres(I) :- car(I, _, _).
accepte(I) :- programme(I, J), \+ car_apres(J).
accepte(0) :- \+ car_apres(0).

/* ==== convertir_termes (bpmn.go, Build) ====
   type de chaque noeud, une tache par defaut ; les faits hors du
   vocabulaire de bpmn.pl sont ignores */
task(convertir_termes).
dataObject(noeuds).
memberOf(bpmn, convertir_termes).
memberOf(bpmn, noeuds).
link(programme, convertir_termes, '').
link(convertir_termes, noeuds, '').
link(convertir_termes, format_valide, '').

realise(convertir_termes, X, T) :- noeud(X, T).
realise(convertir_termes, X, task) :- noeud_simple(X).
noeud(X, xor) :- xor(X).
noeud(X, or) :- or(X).
noeud(X, and) :- and(X).
noeud(X, subprocess) :- subprocess(X).
noeud(X, callActivity) :- callActivity(X).
noeud(X, eventSubprocess) :- eventSubprocess(X).
noeud(X, transaction) :- transaction(X).
noeud(X, dataObject) :- dataObject(X).
noeud(X, dataStore) :- dataStore(X).
noeud(X, catchEvent) :- catchEvent(X).
noeud(X, throwEvent) :- throwEvent(X).
noeud(X, T) :- task_kind(X, T).
noeud(X, task) :- task(X), generic(X).
type_connu(X) :- noeud(X, _).
noeud_simple(X) :- node(X), \+ type_connu(X).

/* ==== format_valide (bpmn.go, parse) ====
   nombre d'arguments des relations */
xor(format_valide).
memberOf(bpmn, format_valide).
link(format_valide, valider_references, 'oui').
link(format_valide, erreur, 'non').

condition(format_valide, oui) :- \+ refuse(format_valide, _).
condition(format_valide, non) :- refuse(format_valide, _).
refuse(format_valide, X) :- error(bad_format, X).

/* ==== valider_references (bpmn.go, validate) ====
   tout element cite existe, un pool contient des lanes,
   une lane contient des noeuds */
task(valider_references).
memberOf(bpmn, valider_references).
link(valider_references, references_valides, '').

realise(valider_references, reference, X) :- refuse(references_valides, X).

/* ==== references_valides (bpmn.go, validate) ==== */
xor(references_valides).
memberOf(bpmn, references_valides).
link(references_valides, trier_graphe, 'oui').
link(references_valides, erreur, 'non').

condition(references_valides, oui) :- \+ refuse(references_valides, _).
condition(references_valides, non) :- refuse(references_valides, _).
refuse(references_valides, X) :- error(unknown_reference, X).
refuse(references_valides, X) :- error(pool_member_not_lane, X).
refuse(references_valides, X) :- error(lane_member_not_node, X).

/* ==== trier_graphe (xml.go, collect) ====
   processus de chaque noeud, un seul parent par element */
task(trier_graphe).
memberOf(bpmn, trier_graphe).
link(noeuds, trier_graphe, '').
link(trier_graphe, construire_document, '').

realise(trier_graphe, X, P) :- process(X, P).

/* ==== construire_document (xml.go, document) ====
   nature de chaque lien, puis element BPMN de chaque noeud */
task(construire_document).
memberOf(bpmn, construire_document).
link(construire_document, liens_representables, '').

realise(construire_document, X, B) :- balise(X, B).
est_evenement(X) :- event_position(X, _).
balise(X, startEvent) :- event_position(X, start).
balise(X, endEvent) :- event_position(X, end).
balise(X, intermediateCatchEvent) :- event_position(X, catch).
balise(X, intermediateThrowEvent) :- event_position(X, throw).
balise(X, boundaryEvent) :- event_position(X, boundary).
balise(X, task) :- generic(X), \+ est_evenement(X).
balise(X, task) :- undefined_task(X).
balise(X, serviceTask) :- service_task(X).
balise(X, userTask) :- user_task(X).
balise(X, receiveTask) :- receive_task(X).
balise(X, businessRuleTask) :- business_rule_task(X).
balise(X, scriptTask) :- script_task(X).
balise(X, sendTask) :- send_task(X).
balise(X, manualTask) :- manual_task(X).
balise(X, exclusiveGateway) :- xor(X).
balise(X, inclusiveGateway) :- or(X).
balise(X, parallelGateway) :- and(X).
balise(X, subProcess) :- subprocess(X).
balise(X, subProcess) :- eventSubprocess(X).
balise(X, callActivity) :- callActivity(X).
balise(X, transaction) :- transaction(X).
balise(X, dataObjectReference) :- dataObject(X).
balise(X, dataStoreReference) :- dataStore(X).

/* ==== liens_representables (xml.go, checkLink et checkEventData) ====
   liens sans equivalent en BPMN */
xor(liens_representables).
memberOf(bpmn, liens_representables).
link(liens_representables, placer_diagramme, 'oui').
link(liens_representables, erreur, 'non').

condition(liens_representables, oui) :- \+ refuse(liens_representables, _).
condition(liens_representables, non) :- refuse(liens_representables, _).
refuse(liens_representables, X) :- error(node_with_members, X).
refuse(liens_representables, X) :- error(several_parents, X).
refuse(liens_representables, X) :- error(link_on_lane, X).
refuse(liens_representables, X) :- error(sequence_on_pool, X).
refuse(liens_representables, X) :- error(message_on_gateway, X).
refuse(liens_representables, X) :- error(bad_data_link, X).
refuse(liens_representables, X) :- error(catch_event_reads_data, X).
refuse(liens_representables, X) :- error(throw_event_writes_data, X).

/* ==== placer_diagramme (layout.go, columns) ====
   hors d'un cycle, la cible est placee a droite de la source */
task(placer_diagramme).
memberOf(bpmn, placer_diagramme).
link(placer_diagramme, serialiser_xml, '').

realise(placer_diagramme, X, Y) :- a_droite(Y, X).
atteint(X, Y) :- link(X, Y, _).
atteint(X, Z) :- atteint(X, Y), link(Y, Z, _).
a_droite(Y, X) :- link(X, Y, _), \+ atteint(Y, X).

/* ==== serialiser_xml (xml.go, GenerateXML) ====
   elements presents dans le XML */
task(serialiser_xml).
memberOf(bpmn, serialiser_xml).
link(serialiser_xml, renvoyer_xml, '').

realise(serialiser_xml, X, B) :- ecrit(X, B).
ecrit(X, B) :- balise(X, B).
ecrit(X, participant) :- pool(X).
ecrit(X, lane) :- lane(X).

/* ==== renvoyer_xml (specs.go, Generate) ====
   le XML n'est renvoye que si aucun controle n'a echoue */
task(renvoyer_xml).
dataObject(xml).
memberOf(api, renvoyer_xml).
memberOf(api, xml).
link(renvoyer_xml, xml, '').
link(renvoyer_xml, termine, '').

realise(renvoyer_xml, xml, X) :- execute(renvoyer_xml), ecrit(X, _).

/* fins du programme : succes ou erreur */
node(termine).
throwEvent(erreur).
memberOf(api, termine).
memberOf(api, erreur).

/* ==== deroulement du processus ====
   execute(X) : l'etape X est atteinte, un xor ne suit que la branche
   dont la condition est vraie */
execute(X) :- event_position(X, start).
execute(Y) :- execute(X), \+ xor(X), flow(X, Y, sequence).
execute(Y) :- execute(X), xor(X), condition(X, B), link(X, Y, B).
