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
lane(website, agency).
lane(back_office, agency).

% ==== steps ====
catchEvent(booking_received, website).
user_task(pay, website).
service_task(refund, website).
send_task(send_reminder, website).
callActivity(issue_ticket, back_office).
throwEvent(undo_payment, back_office).
throwEvent(booking_failed, back_office).
throwEvent(payment_failed, website).
throwEvent(reminder_sent, website).
throwEvent(ticket_sent, back_office).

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
