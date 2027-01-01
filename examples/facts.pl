/* ------------------------------------------------------------------
   Le projet specs decrit par lui-meme : des faits Prolog transformes
   en diagramme BPMN.

   Chaque section contient les faits d'une operation (le diagramme),
   puis sa definition formelle (les regles) :
     applies(Regle, Tache)               la tache applique la regle metier
     business_rule(Regle, Element, ...)  Element (et les autres) respectent la regle
     condition(Controle, Branche)        la branche prise par un xor

   Les regles de validite d'un diagramme sont dans bpmn.pl :
     error(Erreur, Element)              Element enfreint une regle BPMN
     refuse(Controle, Element)           Element fait echouer un xor de controle

   Le programme Go ne dessine que les faits, il ignore les regles.
   Pour interroger le modele :  swipl bpmn.pl examples/facts.pl
   ------------------------------------------------------------------ */

:- discontiguous task/1, xor/1, dataObject/1, dataStore/1, node/1, throwEvent/1.
:- discontiguous memberOf/2, link/3, condition/2, atome/2.
:- discontiguous business_rule_task/1, applies/2, documentation/2.
:- discontiguous business_rule/2, business_rule/3, business_rule/4.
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
business_rule_task(valider_faits).
documentation(valider_faits, 'Refuse une description qui ne forme pas un diagramme BPMN.').
memberOf(api, valider_faits).
link(faits, valider_faits, '').
link(valider_faits, faits_valides, '').

applies(element_conforme, valider_faits).
documentation(element_conforme, 'Un element est conforme si aucun controle de format, de reference ou de lien ne le refuse.').
business_rule(element_conforme, Element) :-
  node(Element), \+ refuse(format_valide, Element), \+ refuse(references_valides, Element),
  \+ refuse(liens_representables, Element).

/* ==== faits_valides (specs.go, Interpreter) ==== */
xor(faits_valides).
memberOf(api, faits_valides).
link(faits_valides, lire_faits, 'oui').
link(faits_valides, erreur, 'non').

condition(faits_valides, oui) :- \+ refuse(faits_valides, _).
condition(faits_valides, non) :- refuse(faits_valides, _).
refuse(faits_valides, Element) :- error(_, Element).

/* ==== lire_faits (specs.go, Generate) ====
   car(Debut, Fin, Classe) : caractere entre les positions Debut et Fin du texte */
task(lire_faits).
dataObject(faits).
memberOf(api, lire_faits).
memberOf(api, faits).
link(faits, lire_faits, '').
link(lire_faits, decouper_tokens, 'ParseString').

/* ==== decouper_tokens (lexer.go) ====
   un mot est la plus longue suite de lettres, un blanc suit son token */
task(decouper_tokens).
dataObject(tokens).
memberOf(lexer, decouper_tokens).
memberOf(lexer, tokens).
link(decouper_tokens, tokens, '').
link(decouper_tokens, empiler_token, 'Parse').
suite(Debut, Fin) :- car(Debut, Fin, lettre).
suite(Debut, Fin) :- suite(Debut, Milieu), car(Milieu, Fin, lettre).
lettre_avant(Position) :- car(_, Position, lettre).
lettre_apres(Position) :- car(Position, _, lettre).
token(Debut, Fin, mot) :- suite(Debut, Fin), \+ lettre_avant(Debut), \+ lettre_apres(Fin).
token(Debut, Fin, virgule) :- car(Debut, Fin, virgule).
token(Debut, Fin, point) :- car(Debut, Fin, point).
token(Debut, Fin, barre) :- car(Debut, Fin, barre).
token(Debut, Fin, ouvrante) :- car(Debut, Fin, ouvrante).
token(Debut, Fin, fermante) :- car(Debut, Fin, fermante).
token(Debut, Fin, implique) :- car(Debut, Fin, implique).
token(Debut, Fin, non) :- car(Debut, Fin, non).
token(Debut, Fin, Type) :- token(Debut, Milieu, Type), car(Milieu, Fin, blanc).

/* ==== empiler_token (parser.go, Parse) ====
   un token est empile de Debut a Fin, un mot devient un atome */
task(empiler_token).
memberOf(parser, empiler_token).
link(tokens, empiler_token, '').
link(empiler_token, reduire_pile, '').
atome(Debut, Fin) :- token(Debut, Fin, mot).

/* ==== reduire_pile (parser.go, match) ====
   chaque regle est une reduction, un terme complet quitte la pile */
task(reduire_pile).
dataObject(programme).
memberOf(parser, reduire_pile).
memberOf(parser, programme).
link(reduire_pile, programme, '').
link(reduire_pile, reste_tokens, '').
atome(Debut, Fin) :- atome(Debut, FinAtome), token(FinAtome, DebutReste, barre), atome(DebutReste, Fin).
liste(Debut, Fin) :- atome(Debut, Fin).
liste(Debut, Fin) :- liste(Debut, FinListe), token(FinListe, DebutAtome, virgule), atome(DebutAtome, Fin).
fait(Debut, Fin) :- atome(Debut, FinNom), token(FinNom, DebutArguments, ouvrante), liste(DebutArguments, FinArguments), token(FinArguments, Fin, fermante).
but(Debut, Fin) :- fait(Debut, Fin).
but(Debut, Fin) :- token(Debut, FinNegation, non), fait(FinNegation, Fin).
queue(Debut, Fin) :- token(Debut, FinImplique, implique), but(FinImplique, Fin).
queue(Debut, Fin) :- queue(Debut, FinButs), token(FinButs, DebutBut, virgule), but(DebutBut, Fin).
terme(Debut, Fin, fait) :- fait(Debut, FinFait), token(FinFait, Fin, point).
terme(Debut, Fin, regle) :- fait(Debut, FinTete), queue(FinTete, FinQueue), token(FinQueue, Fin, point).
terme(Debut, Fin, directive) :- token(Debut, FinImplique, implique), atome(FinImplique, FinNom), liste(FinNom, FinArguments), token(FinArguments, Fin, point).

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
programme(Debut, Fin) :- terme(Debut, Fin, _).
programme(Debut, Fin) :- programme(Debut, Milieu), terme(Milieu, Fin, _).
car_apres(Position) :- car(Position, _, _).
accepte(Debut) :- programme(Debut, Fin), \+ car_apres(Fin).
accepte(0) :- \+ car_apres(0).

/* ==== convertir_termes (bpmn.go, Build) ====
   type de chaque noeud, une tache par defaut ; les faits hors du
   vocabulaire de bpmn.pl sont ignores */
business_rule_task(convertir_termes).
documentation(convertir_termes, 'Donne un type a chaque noeud.').
dataObject(noeuds).
memberOf(bpmn, convertir_termes).
memberOf(bpmn, noeuds).
link(programme, convertir_termes, '').
link(convertir_termes, noeuds, '').
link(convertir_termes, format_valide, '').

applies(type_noeud, convertir_termes).
documentation(type_noeud, 'Un noeud sans type connu est une tache.').
business_rule(type_noeud, Noeud, Type) :- noeud(Noeud, Type).
business_rule(type_noeud, Noeud, task) :- noeud_simple(Noeud).
noeud(Noeud, xor) :- xor(Noeud).
noeud(Noeud, or) :- or(Noeud).
noeud(Noeud, and) :- and(Noeud).
noeud(Noeud, subprocess) :- subprocess(Noeud).
noeud(Noeud, callActivity) :- callActivity(Noeud).
noeud(Noeud, eventSubprocess) :- eventSubprocess(Noeud).
noeud(Noeud, transaction) :- transaction(Noeud).
noeud(Noeud, dataObject) :- dataObject(Noeud).
noeud(Noeud, dataStore) :- dataStore(Noeud).
noeud(Noeud, catchEvent) :- catchEvent(Noeud).
noeud(Noeud, throwEvent) :- throwEvent(Noeud).
noeud(Noeud, Type) :- task_kind(Noeud, Type).
noeud(Noeud, task) :- task(Noeud), generic(Noeud).
type_connu(Noeud) :- noeud(Noeud, _).
noeud_simple(Noeud) :- node(Noeud), \+ type_connu(Noeud).

/* ==== format_valide (bpmn.go, parse) ====
   nombre d'arguments des relations */
xor(format_valide).
memberOf(bpmn, format_valide).
link(format_valide, valider_references, 'oui').
link(format_valide, erreur, 'non').

condition(format_valide, oui) :- \+ refuse(format_valide, _).
condition(format_valide, non) :- refuse(format_valide, _).
refuse(format_valide, Element) :- error(bad_format, Element).

/* ==== valider_references (bpmn.go, validate) ====
   tout element cite existe, un pool contient des lanes,
   une lane contient des noeuds */
business_rule_task(valider_references).
documentation(valider_references, 'Verifie que chaque element cite par une relation est declare.').
memberOf(bpmn, valider_references).
link(valider_references, references_valides, '').

applies(reference_declaree, valider_references).
documentation(reference_declaree, 'Un nom cite par une relation doit designer un noeud ou un participant.').
business_rule(reference_declaree, Element) :- mentioned(Element), exists(Element).

/* ==== references_valides (bpmn.go, validate) ==== */
xor(references_valides).
memberOf(bpmn, references_valides).
link(references_valides, trier_graphe, 'oui').
link(references_valides, erreur, 'non').

condition(references_valides, oui) :- \+ refuse(references_valides, _).
condition(references_valides, non) :- refuse(references_valides, _).
refuse(references_valides, Element) :- error(unknown_reference, Element).
refuse(references_valides, Element) :- error(pool_member_not_lane, Element).
refuse(references_valides, Element) :- error(lane_member_not_node, Element).

/* ==== trier_graphe (xml.go, collect) ====
   processus de chaque noeud, un seul parent par element */
business_rule_task(trier_graphe).
documentation(trier_graphe, 'Repartit les noeuds entre les processus.').
memberOf(bpmn, trier_graphe).
link(noeuds, trier_graphe, '').
link(trier_graphe, construire_document, '').

applies(processus_noeud, trier_graphe).
documentation(processus_noeud, 'Un noeud appartient au processus de son pool, ou au processus par defaut.').
business_rule(processus_noeud, Noeud, Processus) :- process(Noeud, Processus).

/* ==== construire_document (xml.go, document) ====
   nature de chaque lien, puis element BPMN de chaque noeud */
business_rule_task(construire_document).
documentation(construire_document, 'Choisit l\'element BPMN de chaque noeud et de chaque lien.').
memberOf(bpmn, construire_document).
link(construire_document, liens_representables, '').

applies(element_bpmn, construire_document).
documentation(element_bpmn, 'La balise BPMN depend du type du noeud et de sa position dans le flux.').
business_rule(element_bpmn, Noeud, Balise) :- balise(Noeud, Balise).
applies(nature_lien, construire_document).
documentation(nature_lien, 'Un lien est une sequence dans un processus, un message entre deux, une association avec une donnee.').
business_rule(nature_lien, Source, Cible, Nature) :- flow(Source, Cible, Nature).
est_evenement(Noeud) :- event_position(Noeud, _).
balise(Noeud, startEvent) :- event_position(Noeud, start).
balise(Noeud, endEvent) :- event_position(Noeud, end).
balise(Noeud, intermediateCatchEvent) :- event_position(Noeud, catch).
balise(Noeud, intermediateThrowEvent) :- event_position(Noeud, throw).
balise(Noeud, boundaryEvent) :- event_position(Noeud, boundary).
balise(Noeud, task) :- generic(Noeud), \+ est_evenement(Noeud).
balise(Noeud, task) :- undefined_task(Noeud).
balise(Noeud, serviceTask) :- service_task(Noeud).
balise(Noeud, userTask) :- user_task(Noeud).
balise(Noeud, receiveTask) :- receive_task(Noeud).
balise(Noeud, businessRuleTask) :- business_rule_task(Noeud).
balise(Noeud, scriptTask) :- script_task(Noeud).
balise(Noeud, sendTask) :- send_task(Noeud).
balise(Noeud, manualTask) :- manual_task(Noeud).
balise(Noeud, exclusiveGateway) :- xor(Noeud).
balise(Noeud, inclusiveGateway) :- or(Noeud).
balise(Noeud, parallelGateway) :- and(Noeud).
balise(Noeud, subProcess) :- subprocess(Noeud).
balise(Noeud, subProcess) :- eventSubprocess(Noeud).
balise(Noeud, callActivity) :- callActivity(Noeud).
balise(Noeud, transaction) :- transaction(Noeud).
balise(Noeud, dataObjectReference) :- dataObject(Noeud).
balise(Noeud, dataStoreReference) :- dataStore(Noeud).

/* ==== liens_representables (xml.go, checkLink et checkEventData) ====
   liens sans equivalent en BPMN */
xor(liens_representables).
memberOf(bpmn, liens_representables).
link(liens_representables, placer_diagramme, 'oui').
link(liens_representables, erreur, 'non').

condition(liens_representables, oui) :- \+ refuse(liens_representables, _).
condition(liens_representables, non) :- refuse(liens_representables, _).
refuse(liens_representables, Element) :- error(node_with_members, Element).
refuse(liens_representables, Element) :- error(several_parents, Element).
refuse(liens_representables, Element) :- error(link_on_lane, Element).
refuse(liens_representables, Element) :- error(sequence_on_pool, Element).
refuse(liens_representables, Element) :- error(message_on_gateway, Element).
refuse(liens_representables, Element) :- error(bad_data_link, Element).
refuse(liens_representables, Element) :- error(catch_event_reads_data, Element).
refuse(liens_representables, Element) :- error(throw_event_writes_data, Element).

/* ==== placer_diagramme (layout.go, columns) ====
   hors d'un cycle, la cible est placee a droite de la source */
task(placer_diagramme).
memberOf(bpmn, placer_diagramme).
link(placer_diagramme, serialiser_xml, '').
atteint(Depart, Arrivee) :- link(Depart, Arrivee, _).
atteint(Depart, Arrivee) :- atteint(Depart, Etape), link(Etape, Arrivee, _).
a_droite(Cible, Source) :- link(Source, Cible, _), \+ atteint(Cible, Source).

/* ==== serialiser_xml (xml.go, GenerateXML) ====
   elements presents dans le XML */
task(serialiser_xml).
memberOf(bpmn, serialiser_xml).
link(serialiser_xml, renvoyer_xml, '').
ecrit(Element, Balise) :- balise(Element, Balise).
ecrit(Element, participant) :- pool(Element).
ecrit(Element, lane) :- lane(Element).

/* ==== renvoyer_xml (specs.go, Generate) ====
   le XML n'est renvoye que si aucun controle n'a echoue */
task(renvoyer_xml).
dataObject(xml).
memberOf(api, renvoyer_xml).
memberOf(api, xml).
link(renvoyer_xml, xml, '').
link(renvoyer_xml, termine, '').

/* fins du programme : succes ou erreur */
node(termine).
throwEvent(erreur).
memberOf(api, termine).
memberOf(api, erreur).

/* ==== deroulement du processus ====
   execute(Etape) : l'etape Etape est atteinte, un xor ne suit que la branche
   dont la condition est vraie */
execute(Etape) :- event_position(Etape, start).
execute(Suivante) :- execute(Etape), \+ xor(Etape), flow(Etape, Suivante, sequence).
execute(Suivante) :- execute(Etape), xor(Etape), condition(Etape, Branche), link(Etape, Suivante, Branche).
