% ------------------------------------------------------------------
% BPMN vocabulary: the kinds of elements a diagram can contain, and
% the rules that classify them.
%
% A diagram is described by facts in another file (see examples/):
%   task(pay).                    pay is a task
%   task(pay, sales).             pay is a task of the lane sales
%   link(pay, ship, 'ok').        an arrow from pay to ship, labelled ok
%   lane(sales, shop).            sales is a lane of the pool shop
% The label of a link is mandatory here, use '' when there is none.
%
% To query a diagram:  swipl bpmn.pl examples/facts.pl
%
% Reading a rule:  a(X) :- b(X), \+ c(X).
% means "X is an a if X is a b and X is not known to be a c".
% Several rules with the same head are alternatives (or).
%
% Reference: https://camunda.com/bpmn/reference/
% ------------------------------------------------------------------

% ==== declarations ====
% dynamic: the predicate may have no fact at all, a query on it then
% fails instead of raising an "unknown procedure" error

% gateways (xor, or, and), containers (pool, lane)
:- dynamic xor/1, or/1, and/1, pool/1, lane/1.
% link(Source, Target, Label)
:- dynamic link/3.
% wrong number of arguments, declared only to be reported by error/2
:- dynamic link/1, link/4.
% memberOf/2 no longer exists, declared only to be reported by error/2
:- dynamic memberOf/2.
% activities, each kind is explained below
:- dynamic task/1, subprocess/1, callActivity/1, eventSubprocess/1, transaction/1.
% kinds of tasks
:- dynamic service_task/1, user_task/1, receive_task/1, business_rule_task/1.
:- dynamic script_task/1, send_task/1, manual_task/1, undefined_task/1.
% data read or written by the process
:- dynamic dataObject/1, dataStore/1.
% events; eventType(Event, Type) tells what triggers one, see
% known_event_type/1. The third argument of eventType/3 is a detail:
%   message, signal, error, escalation    its name
%   timer                                 an ISO 8601 date, duration or cycle
%   conditional                           the condition
%   compensation                          the activity to compensate
:- dynamic catchEvent/1, throwEvent/1, eventType/2, eventType/3.
% attachedTo(Event, Activity): boundary event, on the border of an activity
% nonInterrupting(Event): the activity goes on when the event occurs
% compensates(Handler, Activity): Handler undoes the work of Activity
% calls(CallActivity, Process): the process started by a call activity,
% either a pool of the diagram or the id of a process defined elsewhere
:- dynamic attachedTo/2, nonInterrupting/1, compensates/2, calls/2.
% table: remember the answers already found, so that reachable/2
% terminates even when the diagram contains a loop
:- table reachable/2.
% discontiguous: the clauses of a predicate may be spread over the file
:- discontiguous node/1, activity/1, task/1, error/2, documentation/2.
% multifile: other files may add clauses instead of replacing these
:- multifile node/1, activity/1, task/1.
% applies(Rule, Task): links a business rule to the business rule task using it
% business_rule(Rule, X, ...): X (and the other arguments) comply with Rule. The
% number of arguments varies. documentation(Rule, Text) tells the intent of the
% rule in natural language, it is mandatory
:- dynamic applies/2.
% up to 20 arguments, the name of the rule included: the Go interpreter only reads
% the clauses of declared predicates, and reports a permission_error beyond
:- dynamic business_rule/1, business_rule/2, business_rule/3, business_rule/4.
:- dynamic business_rule/5, business_rule/6, business_rule/7, business_rule/8.
:- dynamic business_rule/9, business_rule/10, business_rule/11, business_rule/12.
:- dynamic business_rule/13, business_rule/14, business_rule/15, business_rule/16.
:- dynamic business_rule/17, business_rule/18, business_rule/19, business_rule/20.
% documentation(X, Text): explains a node or a business rule. The text of a node
% is written in the BPMN document as the <documentation> of its element
:- dynamic documentation/2.

% a rule exists as soon as it is written: its clauses are read, never run, so that
% a process is described without sample data
declared_rule(Name, Args) :-
  current_predicate(P), P = business_rule/N,
  functor(Goal, business_rule, N),
  clause(Goal, _),
  Goal =.. [_, Name | Args].


% ==== containers ====
% the declaration of an element may name its container as a second argument: the
% pool of a lane, the lane of a node
:- dynamic lane/2, node/2, task/2, xor/2.
:- dynamic or/2, and/2, service_task/2, user_task/2.
:- dynamic receive_task/2, business_rule_task/2, script_task/2, send_task/2.
:- dynamic manual_task/2, undefined_task/2, subprocess/2, callActivity/2.
:- dynamic eventSubprocess/2, transaction/2, dataObject/2, dataStore/2.
:- dynamic catchEvent/2, throwEvent/2.
:- discontiguous lane/1, node/1, task/1, xor/1.
:- discontiguous or/1, and/1, service_task/1, user_task/1.
:- discontiguous receive_task/1, business_rule_task/1, script_task/1, send_task/1.
:- discontiguous manual_task/1, undefined_task/1, subprocess/1, callActivity/1.
:- discontiguous eventSubprocess/1, transaction/1, dataObject/1, dataStore/1.
:- discontiguous catchEvent/1, throwEvent/1, lane/2, node/2.
:- discontiguous task/2, xor/2, or/2, and/2.
:- discontiguous service_task/2, user_task/2, receive_task/2, business_rule_task/2.
:- discontiguous script_task/2, send_task/2, manual_task/2, undefined_task/2.
:- discontiguous subprocess/2, callActivity/2, eventSubprocess/2, transaction/2.
:- discontiguous dataObject/2, dataStore/2, catchEvent/2, throwEvent/2.
:- multifile lane/1, node/1, task/1, xor/1.
:- multifile or/1, and/1, service_task/1, user_task/1.
:- multifile receive_task/1, business_rule_task/1, script_task/1, send_task/1.
:- multifile manual_task/1, undefined_task/1, subprocess/1, callActivity/1.
:- multifile eventSubprocess/1, transaction/1, dataObject/1, dataStore/1.
:- multifile catchEvent/1, throwEvent/1, lane/2, node/2.
:- multifile task/2, xor/2, or/2, and/2.
:- multifile service_task/2, user_task/2, receive_task/2, business_rule_task/2.
:- multifile script_task/2, send_task/2, manual_task/2, undefined_task/2.
:- multifile subprocess/2, callActivity/2, eventSubprocess/2, transaction/2.
:- multifile dataObject/2, dataStore/2, catchEvent/2, throwEvent/2.
% declared this way, it is of that kind
lane(X) :- lane(X, _).
node(X) :- node(X, _).
task(X) :- task(X, _).
xor(X) :- xor(X, _).
or(X) :- or(X, _).
and(X) :- and(X, _).
service_task(X) :- service_task(X, _).
user_task(X) :- user_task(X, _).
receive_task(X) :- receive_task(X, _).
business_rule_task(X) :- business_rule_task(X, _).
script_task(X) :- script_task(X, _).
send_task(X) :- send_task(X, _).
manual_task(X) :- manual_task(X, _).
undefined_task(X) :- undefined_task(X, _).
subprocess(X) :- subprocess(X, _).
callActivity(X) :- callActivity(X, _).
eventSubprocess(X) :- eventSubprocess(X, _).
transaction(X) :- transaction(X, _).
dataObject(X) :- dataObject(X, _).
dataStore(X) :- dataStore(X, _).
catchEvent(X) :- catchEvent(X, _).
throwEvent(X) :- throwEvent(X, _).
% held(X, Container): the declaration of X names Container
held(X, C) :- lane(X, C).
held(X, C) :- node(X, C).
held(X, C) :- task(X, C).
held(X, C) :- xor(X, C).
held(X, C) :- or(X, C).
held(X, C) :- and(X, C).
held(X, C) :- service_task(X, C).
held(X, C) :- user_task(X, C).
held(X, C) :- receive_task(X, C).
held(X, C) :- business_rule_task(X, C).
held(X, C) :- script_task(X, C).
held(X, C) :- send_task(X, C).
held(X, C) :- manual_task(X, C).
held(X, C) :- undefined_task(X, C).
held(X, C) :- subprocess(X, C).
held(X, C) :- callActivity(X, C).
held(X, C) :- eventSubprocess(X, C).
held(X, C) :- transaction(X, C).
held(X, C) :- dataObject(X, C).
held(X, C) :- dataStore(X, C).
held(X, C) :- catchEvent(X, C).
held(X, C) :- throwEvent(X, C).

% ==== position in the flow ====
% deduced from the links, no fact is needed

% Start event: where the process begins. A node with an outgoing link and
% no incoming one. Boundary events are excluded: they have no incoming
% link either, but they are triggered by their activity.
startEvent(X) :- node(X), link(X, _, _), \+ link(_, X, _), \+ attachedTo(X, _).
% End event: where a path of the process finishes. A node with an incoming
% link and no outgoing one.
endEvent(X) :- node(X), link(_, X, _), \+ link(X, _, _).

% reachable(X, Y): Y can be reached from X by following the links,
% either directly...
reachable(X, Y) :- link(X, Y, _).
% ...or through an intermediate node Z
reachable(X, Y) :- link(X, Z, _), reachable(Z, Y).

% ==== nodes ====
% A node is anything that can be drawn in a lane: event, gateway, activity
% or data. node(x) can also be stated directly, without a precise kind.

% ==== nodes - intermediate events ====
% something that happens during the process

% Catch event: the process waits for a trigger, e.g. a message or a timer
node(X) :- catchEvent(X).
% Throw event: the process emits the trigger itself, e.g. sends a message
node(X) :- throwEvent(X).

% ==== nodes - gateways ====
% where the paths split or join; a gateway does no work itself

% Exclusive gateway: exactly one outgoing path is taken
gateway(X) :- xor(X).
% Inclusive gateway: every path whose condition is true is taken,
% one or several
gateway(X) :- or(X).
% Parallel gateway: all the paths are taken, without condition; when they
% join, it waits for all of them
gateway(X) :- and(X).
% every gateway is a node
node(X) :- gateway(X).

% ==== nodes - tasks ====
% A task is a single unit of work, not broken down any further.
% Its kind tells who or what performs it.

% Service task: automated, done by a system, e.g. an API call
task(X) :- service_task(X).
% User task: done by a person with the help of software, e.g. a form
task(X) :- user_task(X).
% Receive task: waits for a message from another participant
task(X) :- receive_task(X).
% Business rule task: a decision computed by a rule engine, e.g. a DMN table
task(X) :- business_rule_task(X).
% Script task: a script run by the process engine itself
task(X) :- script_task(X).
% Send task: sends a message to another participant
task(X) :- send_task(X).
% Manual task: done by a person without any software, e.g. moving a box
task(X) :- manual_task(X).
% Undefined task: the kind is not specified
task(X) :- undefined_task(X).




% task_kind(X, Kind): the kind of a task, when it is stated
task_kind(X, service) :- service_task(X).
task_kind(X, user) :- user_task(X).
task_kind(X, receive) :- receive_task(X).
task_kind(X, business_rule) :- business_rule_task(X).
task_kind(X, script) :- script_task(X).
task_kind(X, send) :- send_task(X).
task_kind(X, manual) :- manual_task(X).
task_kind(X, undefined) :- undefined_task(X).

% ==== nodes - activities ====
% An activity is any work done in the process, simple or composite

% Task: the simplest activity, see above
activity(X) :- task(X).
% Subprocess: an activity that contains its own flow of nodes
activity(X) :- subprocess(X).
% Call activity: runs a process defined elsewhere, which can be reused
activity(X) :- callActivity(X).
% Event subprocess: a subprocess started by an event rather than by a link,
% e.g. to handle an error
activity(X) :- eventSubprocess(X).
% Transaction: a subprocess that succeeds as a whole, or is cancelled and
% has its completed work compensated
activity(X) :- transaction(X).
% every activity is a node
node(X) :- activity(X).


% ==== nodes - data ====
% information used by the process, not a step of it

% Data object: exists only while the process runs, e.g. a draft order
data(X) :- dataObject(X).
% Data store: persists after the process ends, e.g. a database or a file
data(X) :- dataStore(X).
% every piece of data is a node
node(X) :- data(X).

% ==== participants ====
% who is responsible for the nodes; participants are not nodes

% Pool: a whole process or organisation. Pools communicate with messages.
participant(X) :- pool(X).
% Lane: a subdivision of a pool, e.g. a role, a team or a component
participant(X) :- lane(X).

% ==== flows ====
% the nature of a link depends on what it connects

% process(X, P): X belongs to the process of the pool P, or to the default
% process when it is in no pool
process(P, P) :- pool(P).
process(X, P) :- in_lane(X, L), held(L, P), pool(P).
process(X, default) :- node(X), \+ in_pool(X).
in_pool(X) :- in_lane(X, L), held(L, P), pool(P).
% a boundary event is in the lane of its activity, no need to state it
in_lane(X, L) :- held(X, L).
in_lane(X, L) :- attachedTo(X, A), \+ held(X, _), held(A, L).
same_process(X, Y) :- process(X, P), process(Y, P).

% a link from or to a piece of data
data_link(X, Y) :- link(X, Y, _), data(X).
data_link(X, Y) :- link(X, Y, _), data(Y).

% Association: data read or written by a node
flow(X, Y, association) :- data_link(X, Y).
% Sequence flow: the order of the steps inside a process
flow(X, Y, sequence) :- link(X, Y, _), \+ data_link(X, Y), same_process(X, Y).
% Message flow: communication between two processes
flow(X, Y, message) :- link(X, Y, _), \+ data_link(X, Y), \+ same_process(X, Y).

% ==== kinds of events ====
% event_position(X, Position): how the event X is drawn. Unlike startEvent/1
% and endEvent/1, only the sequence flows count, and a node known to be
% something else than an event has no position.

% Boundary event: on the border of an activity
event_position(X, boundary) :- attachedTo(X, _).
event_position(X, start) :- catchEvent(X), \+ attachedTo(X, _), first_step(X).
event_position(X, catch) :- catchEvent(X), \+ attachedTo(X, _), \+ first_step(X).
event_position(X, end) :- throwEvent(X), last_step(X).
event_position(X, throw) :- throwEvent(X), \+ last_step(X).
% a generic node at one end of the flow is an event too
event_position(X, start) :- may_be_event(X), first_step(X).
event_position(X, end) :- may_be_event(X), last_step(X).

first_step(X) :- sequence_out(X), \+ sequence_in(X).
last_step(X) :- sequence_in(X), \+ sequence_out(X).
sequence_in(X) :- flow(_, X, sequence).
sequence_out(X) :- flow(X, _, sequence).

% generic(X): stated with node/1 or task/1 only
generic(X) :- node(X), \+ specific(X).
specific(X) :- gateway(X).
specific(X) :- data(X).
specific(X) :- catchEvent(X).
specific(X) :- throwEvent(X).
specific(X) :- task_kind(X, _).
specific(X) :- subprocess(X).
specific(X) :- callActivity(X).
specific(X) :- eventSubprocess(X).
specific(X) :- transaction(X).

% data hints at a task, unless a type is stated
may_be_event(X) :- generic(X), \+ used_as_activity(X), event_type(X, _).
may_be_event(X) :- generic(X), \+ used_as_activity(X), \+ data_link(X, _), \+ data_link(_, X).
used_as_activity(X) :- attachedTo(_, X).
used_as_activity(X) :- compensates(X, _).
used_as_activity(X) :- compensates(_, X).

event_type(X, T) :- eventType(X, T).
event_type(X, T) :- eventType(X, T, _).

% known_event_type(Type): what can trigger an event
known_event_type(T) :- allowed_type(boundary, T).
known_event_type(terminate).

% allowed_type(Position, Type)
% message: sent by another participant; signal: broadcast to everybody
allowed_type(P, message) :- any_position(P).
allowed_type(P, signal) :- any_position(P).
% timer: a date or a delay; conditional: a condition becomes true
allowed_type(P, timer) :- waiting_position(P).
allowed_type(P, conditional) :- waiting_position(P).
% escalation: reported to a higher level, without stopping the work
allowed_type(P, escalation) :- raising_position(P).
allowed_type(boundary, escalation).
% compensation: undo the work already done
allowed_type(P, compensation) :- raising_position(P).
allowed_type(boundary, compensation).
% error: always the end of a path
allowed_type(end, error).
allowed_type(boundary, error).
% terminate: stops all the paths of the process
allowed_type(end, terminate).
% cancel: a transaction is cancelled
allowed_type(boundary, cancel).

any_position(P) :- waiting_position(P).
any_position(P) :- raising_position(P).
waiting_position(start).
waiting_position(catch).
waiting_position(boundary).
raising_position(throw).
raising_position(end).

% ===== validity ====
% error(Kind, X): X breaks a rule that every diagram must follow.
% A diagram is valid when error(Kind, X) has no answer.



% a business rule that no task applies
error(business_rule_unapplied, R) :- declared_rule(R, _), \+ applies(R, _).
% a business rule whose intent is not told
error(business_rule_undocumented, R) :- declared_rule(R, _), \+ documentation(R, _).
% a node without any link, compensation aside: it is not part of the flow
error(not_reachable, X) :- node(X), \+ link(X, _, _), \+ link(_, X, _), \+ for_compensation(X).
for_compensation(X) :- compensates(X, _).
for_compensation(X) :- attachedTo(X, A), event_type(X, compensation), compensates(_, A).

% memberOf(Container, Element) is now Kind(Element, Container)
error(removed_predicate, memberOf) :- memberOf(_, _).
% a link with a wrong number of arguments
error(bad_format, X) :- link(X).
error(bad_format, X) :- link(X, _, _, _).

% a relation mentions an element that is not declared
error(unknown_reference, X) :- mentioned(X), \+ exists(X).
exists(X) :- node(X).
exists(X) :- participant(X).
mentioned(X) :- link(X, _, _).
mentioned(X) :- link(_, X, _).
mentioned(X) :- held(_, X).
mentioned(X) :- event_type(X, _).
mentioned(X) :- eventType(_, compensation, X).
mentioned(X) :- attachedTo(X, _).
mentioned(X) :- attachedTo(_, X).
mentioned(X) :- nonInterrupting(X).
mentioned(X) :- compensates(X, _).
mentioned(X) :- compensates(_, X).
mentioned(X) :- calls(X, _).

% nodes, business rules and predicates are documented: anything else is a typo
error(documentation_without_node, X) :- documentation(X, _), \+ node(X), \+ declared_rule(X, _), \+ predicate(X).
predicate(X) :- current_predicate(P), P = X/_.
% the text is a quoted atom: not a number, a "string" nor a variable
error(bad_documentation, X) :- documentation(X, Text), \+ atom(Text).

% a pool contains only lanes
error(pool_member_not_lane, X) :- held(X, P), pool(P), \+ lane(X).
% a lane contains only nodes
error(lane_member_not_node, X) :- held(X, L), lane(L), \+ node(X).
% a node contains nothing
error(node_with_members, X) :- held(_, X), node(X).
% an element belongs to a single container
error(several_parents, X) :- held(X, P), held(X, Q), dif(P, Q).

% a lane has no link, only its nodes do
error(link_on_lane, X) :- link(X, _, _), lane(X).
error(link_on_lane, X) :- link(_, X, _), lane(X).
% a pool is not a step of a sequence, it can only exchange messages
error(sequence_on_pool, X) :- flow(X, _, sequence), pool(X).
error(sequence_on_pool, X) :- flow(_, X, sequence), pool(X).
% a gateway neither sends nor receives messages
error(message_on_gateway, X) :- flow(X, Y, message), gateway(X), exists(Y).
error(message_on_gateway, X) :- flow(Y, X, message), gateway(X), exists(Y).

% data is linked neither to other data, nor to a participant, nor to a gateway
error(bad_data_link, X) :- reads_data(X), without_data(X).
error(bad_data_link, X) :- writes_data(X), without_data(X).
reads_data(X) :- link(D, X, _), data(D).
writes_data(X) :- link(X, D, _), data(D).
without_data(X) :- data(X).
without_data(X) :- participant(X).
without_data(X) :- gateway(X).
% a catch event can only write data
error(catch_event_reads_data, X) :- catchEvent(X), reads_data(X).
% a throw event can only read data
error(throw_event_writes_data, X) :- throwEvent(X), writes_data(X).

% the type of an event is not one of known_event_type/1
error(unknown_event_type, X) :- event_type(X, T), \+ known_event_type(T).
% the type does not suit the position of the event, or X is not an event
error(bad_event_type, X) :- event_type(X, T), exists(X), known_event_type(T), \+ suitable_type(X, T).
% only a transaction can be cancelled
error(bad_event_type, X) :- event_type(X, cancel), attachedTo(X, A), exists(A), \+ transaction(A).
suitable_type(X, T) :- event_position(X, P), allowed_type(P, T).

% a boundary event is a catch event, on a single activity and in its lane
error(bad_attachment, X) :- attachedTo(X, _), exists(X), \+ catchEvent(X).
error(bad_attachment, X) :- attachedTo(X, A), exists(A), \+ activity(A).
error(bad_attachment, X) :- attachedTo(X, A), attachedTo(X, B), dif(A, B).
error(bad_attachment, X) :- attachedTo(X, A), held(X, L), \+ held(A, L).
% a boundary event needs a type
error(boundary_without_type, X) :- attachedTo(X, _), catchEvent(X), \+ event_type(X, _).
% a boundary event is triggered by its activity, not by a sequence
error(sequence_to_boundary, X) :- flow(_, X, sequence), attachedTo(X, _).
% only a boundary event can be non interrupting, and some types never are
error(bad_non_interrupting, X) :- nonInterrupting(X), exists(X), \+ attachedTo(X, _).
error(bad_non_interrupting, X) :- nonInterrupting(X), event_type(X, T), always_interrupting(T).
always_interrupting(error).
always_interrupting(cancel).
always_interrupting(compensation).

% an activity is compensated by a single activity of the same process
error(bad_compensation, H) :- compensates(H, A), exists(H), exists(A), \+ can_compensate(H, A).
error(bad_compensation, H) :- compensates(H, A), compensates(G, A), dif(G, H).
can_compensate(H, A) :- activity(H), activity(A), dif(H, A), same_process(H, A).
% a compensation handler is out of the normal flow
error(compensation_in_flow, H) :- compensates(H, _), sequence_in(H).
error(compensation_in_flow, H) :- compensates(H, _), sequence_out(H).

% only a call activity calls a process, and only one
error(bad_call, X) :- calls(X, _), exists(X), \+ callActivity(X).
error(bad_call, X) :- calls(X, P), calls(X, Q), dif(P, Q).
