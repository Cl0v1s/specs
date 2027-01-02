% ------------------------------------------------------------------
% Bank: a customer asks for a loan, refunded monthly without interest.
%
%   loan_requested -> check_affordability -> affordable?
%     -yes-> send_offer -> receive_signature -> pay_out -> loan_granted
%     -no--> loan_refused
%
% Draw it:   with specs.Generate, see README.md
% Query it:  swipl bpmn.pl examples/loan.pl
% ------------------------------------------------------------------

% ==== who ====
pool(bank).
lane(advice).
lane(back_office).

% ==== steps ====
node(loan_requested).
business_rule_task(check_affordability).
xor(affordable).
send_task(send_offer).
receive_task(receive_signature).
service_task(pay_out).
node(loan_granted).
node(loan_refused).

memberOf(bank, advice).
memberOf(bank, back_office).
memberOf(advice, loan_requested).
memberOf(advice, check_affordability).
memberOf(advice, affordable).
memberOf(advice, loan_refused).
memberOf(back_office, send_offer).
memberOf(back_office, receive_signature).
memberOf(back_office, pay_out).
memberOf(back_office, loan_granted).

% ==== flow ====
link(loan_requested, check_affordability, '').
link(check_affordability, affordable, '').
link(affordable, send_offer, 'yes').
link(affordable, loan_refused, 'no').
link(send_offer, receive_signature, '').
link(receive_signature, pay_out, '').
link(pay_out, loan_granted, '').

% ==== business rule ====
% business_rule(Rule, Request): the loan of Request can be granted
applies(loan_is_affordable, check_affordability).
documentation(check_affordability, 'Decides whether the customer can afford the loan.').
documentation(loan_is_affordable, 'An adult without unpaid debt, refunding in at most 84 months, and no more than 35 percent of the income each month.').
business_rule(loan_is_affordable, Request) :-
  request(Request, Customer, Amount, Months),
  adult(Customer), \+ defaulted(Customer),
  Months =< 84,
  income(Customer, Income),
  Payment is Amount / Months,
  Payment =< Income * 35 / 100.

% ==== check_affordability ====
adult(Customer) :- age(Customer, Age), Age >= 18.

% condition(Gateway, Request, Branch): the branch taken for a request
condition(affordable, Request, yes) :- business_rule(loan_is_affordable, Request).
condition(affordable, Request, no) :- request(Request, _, _, _), \+ business_rule(loan_is_affordable, Request).

% ==== sample data, not drawn ====
%   ?- business_rule(loan_is_affordable, Request).
%   Request = car.
:- dynamic request/4, age/2, income/2, defaulted/1.

% request(Request, Customer, Amount, Months)
request(car, alice, 12000, 48).
request(house, alice, 200000, 84).
request(scooter, bob, 900, 12).
request(kitchen, carol, 8000, 120).
age(alice, 34).
age(bob, 17).
age(carol, 52).
income(alice, 2800).
income(bob, 600).
income(carol, 3100).
