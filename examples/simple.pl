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
% business_rule(Rule, X, Description): X complies with Rule, Description tells why
% the rule exists
applies(order_can_ship, check_order).
business_rule(order_can_ship, O, 'Never ship an order that is unpaid or that the warehouse cannot fulfil.') :-
  order(O), paid(O), in_stock(O).

% condition(Gateway, Order, Branch): the branch taken for an order
condition(can_ship, O, yes) :- business_rule(order_can_ship, O, _).
condition(can_ship, O, no) :- order(O), \+ business_rule(order_can_ship, O, _).

% The orders are not part of the diagram. Facts such as order(o1) can be stated
% in this file, they are not drawn, or added when querying:
%   ?- assertz(order(o1)), assertz(paid(o1)), assertz(in_stock(o1)).
%   ?- assertz(order(o2)), assertz(paid(o2)).
%   ?- condition(can_ship, Order, Branch).
%   Order = o1, Branch = yes ;
%   Order = o2, Branch = no.
:- dynamic order/1, paid/1, in_stock/1.
