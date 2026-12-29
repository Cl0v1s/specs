% ------------------------------------------------------------------
% Kinds of tasks and events: an online booking.
%
% The payment is interrupted when it is refused, or cancelled after 15
% minutes. The customer is warned after 10 minutes, without interruption.
% If the ticket cannot be issued, the payment is compensated: refunded.
%
% Draw it:   with specs.Generate, see README.md
% Query it:  swipl bpmn.pl examples/events.pl
% ------------------------------------------------------------------

:- discontiguous catchEvent/1.

% ==== who ====
pool(customer).
pool(agency).
lane(website).
lane(back_office).

% ==== steps ====
catchEvent(booking_received).
user_task(pay).
service_task(refund).
send_task(send_reminder).
callActivity(issue_ticket).
throwEvent(undo_payment).
throwEvent(booking_failed).
throwEvent(payment_failed).
throwEvent(reminder_sent).
throwEvent(ticket_sent).

% ==== events ====
% eventType(Event, Type, Detail)
eventType(booking_received, message, 'Booking').
eventType(undo_payment, compensation, pay).
eventType(booking_failed, error, 'No ticket').
eventType(ticket_sent, message, 'Ticket').
eventType(refused, error, 'Payment refused').
eventType(almost_late, timer, 'PT10M').
eventType(too_late, timer, 'PT15M').
eventType(no_ticket, error, 'No ticket').

% boundary events are in the lane of their activity
catchEvent(refused).
catchEvent(almost_late).
catchEvent(too_late).
catchEvent(no_ticket).
attachedTo(refused, pay).
attachedTo(almost_late, pay).
attachedTo(too_late, pay).
attachedTo(no_ticket, issue_ticket).
nonInterrupting(almost_late).

% ==== compensation and calls ====
compensates(refund, pay).
calls(issue_ticket, 'ticketing').

% ==== containers ====
memberOf(agency, website).
memberOf(agency, back_office).
memberOf(website, booking_received).
memberOf(website, pay).
memberOf(website, refund).
memberOf(website, send_reminder).
memberOf(website, reminder_sent).
memberOf(website, payment_failed).
memberOf(back_office, issue_ticket).
memberOf(back_office, undo_payment).
memberOf(back_office, booking_failed).
memberOf(back_office, ticket_sent).

% ==== flow ====
link(customer, booking_received, '').
link(booking_received, pay, '').
link(pay, issue_ticket, '').
link(issue_ticket, ticket_sent, '').
link(ticket_sent, customer, '').
link(refused, payment_failed, '').
link(too_late, payment_failed, '').
link(almost_late, send_reminder, '').
link(send_reminder, reminder_sent, '').
link(no_ticket, undo_payment, '').
link(undo_payment, booking_failed, '').
