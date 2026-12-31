% ------------------------------------------------------------------
% A simple diagram: an order is checked, then shipped or refused.
%
%   order_received -> check_order -> can_ship? -yes-> ship_order -> order_shipped
%                                              -no--> order_refused
%
% Draw it:   with specs.Generate, see README.md
% Query it:  swipl bpmn.pl examples/simple.pl
% ------------------------------------------------------------------

% ==== who ====
pool(shop).
lane(sales).
lane(warehouse).

% ==== steps ====
node(order_received).
business_rule_task(check_order).
xor(can_ship).
manual_task(ship_order).
node(order_shipped).
node(order_refused).

memberOf(shop, sales).
memberOf(shop, warehouse).
memberOf(sales, order_received).
memberOf(sales, check_order).
memberOf(sales, can_ship).
memberOf(sales, order_refused).
memberOf(warehouse, ship_order).
memberOf(warehouse, order_shipped).

% ==== flow ====
link(order_received, check_order, '').
link(check_order, can_ship, '').
link(can_ship, ship_order, 'yes').
link(can_ship, order_refused, 'no').
link(ship_order, order_shipped, '').

% ==== business rule ====
% business_rule(Rule, X): X complies with Rule, documentation(Rule, Text) tells why
% the rule exists
applies(order_can_ship, check_order).
documentation(order_can_ship, 'Never ship an order that is unpaid or that the warehouse cannot fulfil.').
business_rule(order_can_ship, O) :-
  order(O), paid(O), in_stock(O).

% ==== check_order ====
% paid: the payment has been received, and not given back since
paid(O) :- payment(O, received), \+ payment(O, refunded).
% in stock: none of the items of the order is missing
in_stock(O) :- order(O), \+ missing_item(O, _).
missing_item(O, Item) :- order_line(O, Item), \+ available(Item).

% why an order is refused
refusal(O, unpaid) :- order(O), \+ paid(O).
refusal(O, out_of_stock) :- missing_item(O, _).

% condition(Gateway, Order, Branch): the branch taken for an order
condition(can_ship, O, yes) :- business_rule(order_can_ship, O).
condition(can_ship, O, no) :- order(O), \+ business_rule(order_can_ship, O).

% ==== sample data, not drawn ====
%   ?- condition(can_ship, Order, Branch).
%   Order = o1, Branch = yes ;
%   Order = o2, Branch = no ;
%   Order = o3, Branch = no.
:- dynamic order/1, order_line/2, payment/2, available/1.

order(o1).
order(o2).
order(o3).
order_line(o1, chair).
order_line(o2, table).
order_line(o3, chair).
order_line(o3, lamp).
payment(o1, received).
payment(o3, received).
available(chair).
available(table).
