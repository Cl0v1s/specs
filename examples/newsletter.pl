% ------------------------------------------------------------------
% User management: a user subscribes to a newsletter.
%
%   subscription_requested -> check_subscription -> can_subscribe?
%     -yes-> send_confirmation -> receive_confirmation -> add_to_list
%            -> user_subscribed
%     -no--> subscription_refused
%
% Draw it:   with specs.Generate, see README.md
% Query it:  swipl bpmn.pl examples/newsletter.pl
% ------------------------------------------------------------------

% ==== who ====
pool(user_management).
lane(accounts).
lane(mailing).

% ==== steps ====
node(subscription_requested).
business_rule_task(check_subscription).
xor(can_subscribe).
send_task(send_confirmation).
receive_task(receive_confirmation).
service_task(add_to_list).
node(user_subscribed).
node(subscription_refused).

memberOf(user_management, accounts).
memberOf(user_management, mailing).
memberOf(accounts, subscription_requested).
memberOf(accounts, check_subscription).
memberOf(accounts, can_subscribe).
memberOf(accounts, subscription_refused).
memberOf(mailing, send_confirmation).
memberOf(mailing, receive_confirmation).
memberOf(mailing, add_to_list).
memberOf(mailing, user_subscribed).

% ==== flow ====
link(subscription_requested, check_subscription, '').
link(check_subscription, can_subscribe, '').
link(can_subscribe, send_confirmation, 'yes').
link(can_subscribe, subscription_refused, 'no').
link(send_confirmation, receive_confirmation, '').
link(receive_confirmation, add_to_list, '').
link(add_to_list, user_subscribed, '').

% ==== business rule ====
% business_rule(Rule, User, Newsletter): User may subscribe to Newsletter
applies(user_can_subscribe, check_subscription).
documentation(check_subscription, 'Decides whether the user may subscribe to the newsletter.').
documentation(user_can_subscribe, 'Only an active user with a verified email subscribes, once, and a premium newsletter needs a premium account.').
business_rule(user_can_subscribe, User, Newsletter) :-
  user(User), newsletter(Newsletter), active(User), email_verified(User),
  \+ subscribed(User, Newsletter), \+ missing_plan(User, Newsletter).

% ==== check_subscription ====
% an account is active as long as it is not suspended
active(User) :- user(User), \+ suspended(User).
% the newsletter is reserved to a plan the user does not have
missing_plan(User, Newsletter) :- user(User), reserved_to(Newsletter, Plan), \+ plan(User, Plan).

% why a subscription is refused
refusal(User, Newsletter, suspended) :- user(User), newsletter(Newsletter), suspended(User).
refusal(User, Newsletter, unverified_email) :- user(User), newsletter(Newsletter), \+ email_verified(User).
refusal(User, Newsletter, already_subscribed) :- subscribed(User, Newsletter).
refusal(User, Newsletter, premium_only) :- newsletter(Newsletter), missing_plan(User, Newsletter).

% condition(Gateway, User, Newsletter, Branch): the branch taken for a request
condition(can_subscribe, User, Newsletter, yes) :- business_rule(user_can_subscribe, User, Newsletter).
condition(can_subscribe, User, Newsletter, no) :- user(User), newsletter(Newsletter), \+ business_rule(user_can_subscribe, User, Newsletter).

% ==== sample data, not drawn ====
%   ?- business_rule(user_can_subscribe, User, product_news).
%   User = alice ;
%   User = bob.
:- dynamic user/1, newsletter/1, email_verified/1, suspended/1.
:- dynamic plan/2, reserved_to/2, subscribed/2.

user(alice).
user(bob).
user(carol).
user(dave).
newsletter(product_news).
newsletter(expert_tips).
email_verified(alice).
email_verified(bob).
email_verified(dave).
suspended(dave).
plan(alice, premium).
plan(bob, free).
plan(carol, free).
plan(dave, premium).
reserved_to(expert_tips, premium).
subscribed(alice, expert_tips).
