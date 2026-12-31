% ------------------------------------------------------------------
% An invalid diagram, on purpose: it triggers every error of bpmn.pl.
% Each mistake is preceded by the errors it causes.
%
% List the errors:  swipl bpmn.pl examples/invalid.pl
%                   ?- error(Kind, X).
% In Go, specs.Generate returns them all in its error, and draws nothing.
% ------------------------------------------------------------------

:- discontiguous node/1, task/1, lane/1, link/3, memberOf/2.
:- discontiguous catchEvent/1, eventType/2, attachedTo/2, compensates/2.

% ==== a valid base ====
pool(shop).
pool(bank).
lane(sales).
lane(warehouse).
memberOf(shop, sales).
memberOf(shop, warehouse).

node(start).
task(prepare).
xor(is_ready).
node(done).
memberOf(sales, start).
memberOf(sales, prepare).
memberOf(sales, is_ready).
memberOf(sales, done).
link(start, prepare, '').
link(prepare, is_ready, '').
link(is_ready, done, 'yes').
link(is_ready, prepare, 'no').

dataObject(invoice).
link(prepare, invoice, '').

% ==== mistakes: format and references ====

% bad_format: a business rule needs a description
business_rule(no_description, X) :- node(X).

% bad_format: a link needs a source, a target and a label
link(prepare).

% unknown_reference: ghost is not declared
link(prepare, ghost, '').

% not_reachable: no link to or from this task
task(forgotten).

% ==== mistakes: pools and lanes ====

% pool_member_not_lane: a task must be in a lane, not directly in a pool
task(pack).
memberOf(shop, pack).
link(prepare, pack, '').

% lane_member_not_node: a lane cannot contain another lane
lane(night_shift).
memberOf(warehouse, night_shift).

% node_with_members: a task cannot contain another one
task(ship).
task(load_truck).
memberOf(ship, load_truck).
link(ship, load_truck, '').

% several_parents: a task is in one lane only
task(invoice_customer).
memberOf(sales, invoice_customer).
memberOf(warehouse, invoice_customer).
link(prepare, invoice_customer, '').

% ==== mistakes: links ====

% link_on_lane: link the nodes of the lane instead
link(prepare, warehouse, '').

% sequence_on_pool: a pool is not a step of its own process
link(shop, prepare, '').

% message_on_gateway: only an activity or an event can send a message
link(is_ready, bank, '').

% ==== mistakes: data ====

% bad_data_link: a gateway cannot read data, the task before it can
link(invoice, is_ready, '').

% catch_event_reads_data: a catch event only writes data
catchEvent(payment_received).
memberOf(sales, payment_received).
link(invoice, payment_received, '').

% throw_event_writes_data: a throw event only reads data
throwEvent(order_sent).
memberOf(sales, order_sent).
link(order_sent, invoice, '').

% ==== mistakes: documentation ====

% documentation_without_node: a pool is not a node
documentation(shop, 'The web shop.').
% bad_documentation: the text must be a quoted atom
documentation(prepare, 42).

% ==== mistakes: business rules ====

% business_rule_unapplied: applies(done_by_sales, SomeTask) is missing
business_rule(done_by_sales, X, 'Only sales deals with the customer.') :- task(X), memberOf(sales, X).

% ==== mistakes: events ====

% unknown_event_type: the type should be message
catchEvent(phone_call).
memberOf(sales, phone_call).
link(prepare, phone_call, '').
eventType(phone_call, phone).

% bad_event_type: a timer is waited for, it cannot be sent
eventType(order_sent, timer).
link(prepare, order_sent, '').

% bad_attachment: only an activity can have a boundary event
catchEvent(too_late).
attachedTo(too_late, is_ready).
eventType(too_late, timer).
link(too_late, done, '').

% boundary_without_type: what interrupts the task?
catchEvent(interrupted).
attachedTo(interrupted, prepare).
link(interrupted, done, '').

% sequence_to_boundary: a boundary event is triggered by its activity
catchEvent(out_of_stock).
attachedTo(out_of_stock, prepare).
eventType(out_of_stock, error).
link(prepare, out_of_stock, '').

% bad_non_interrupting: the event is not on the border of an activity
nonInterrupting(phone_call).

% ==== mistakes: compensation and calls ====

% bad_compensation: a gateway has no work to undo
task(undo_check).
memberOf(sales, undo_check).
compensates(undo_check, is_ready).

% compensation_in_flow: the handler runs only to compensate
task(undo_prepare).
memberOf(sales, undo_prepare).
compensates(undo_prepare, prepare).
link(prepare, undo_prepare, '').

% bad_call: a task is not a call activity
calls(prepare, preparation).
