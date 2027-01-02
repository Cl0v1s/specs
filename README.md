# specs

`specs` is a Go library that turns the description of a process, written as Prolog facts, into a [BPMN 2.0](https://camunda.com/bpmn/reference/) diagram.

The same file serves two purposes:

- **drawing** the process: the library checks the facts, then generates the BPMN XML, layout included;
- **querying** the process: from Go or with SWI-Prolog, you can ask the model questions (what can be reached from this step? which branch is taken in this case?).

## Quick start

Requirements: Go 1.25.3 or later. [SWI-Prolog](https://www.swi-prolog.org/) (`swipl`) is optional, for interactive queries.

```sh
go get github.com/Cl0v1s/specs
```

```go
package main

import (
	"log"
	"os"

	"github.com/Cl0v1s/specs"
)

func main() {
	facts, err := os.ReadFile("process.pl")
	if err != nil {
		log.Fatal(err)
	}

	// check the facts and draw the diagram
	xml, err := specs.Generate(string(facts))
	if err != nil {
		log.Fatal(err)
	}
	if err := os.WriteFile("process.bpmn", []byte(xml), 0o644); err != nil {
		log.Fatal(err)
	}
}
```

Open the result with a BPMN editor such as [bpmn.io](https://demo.bpmn.io) or Camunda Modeler.

## API

Both functions take the content of the file, not its path.

| Function | Role |
| --- | --- |
| `Interpreter(facts string) (*prolog.Interpreter, error)` | validates the facts and returns an [ichiban/prolog](https://github.com/ichiban/prolog) interpreter loaded with them and `bpmn.pl`, ready to be queried |
| `Generate(facts string) (string, error)` | validates the facts and returns the BPMN 2.0 XML |
| `GenerateDMN(facts string, rules ...string) (string, error)` | validates the facts and returns the DMN 1.3 XML of business rules |

Good to know:

- invalid facts, unsupported syntax and undeclared elements are all returned as errors;
- `bpmn.pl` is embedded in the library: there is no file to copy;
- the comments, rules and directives of the file are not drawn.

## Describing a process

```prolog
% who
pool(shop).
lane(sales, shop).

% steps
node(order_received, sales).
task(check_order, sales).
node(done, sales).

% flow
link(order_received, check_order, '').
link(check_order, done, 'ok').
```

Facts of the same predicate must be next to each other. To spread them over the file, declare it at the top: `:- discontiguous link/3, documentation/2.` The declarations of elements need no such line.

| Fact | Meaning |
| --- | --- |
| `pool(x)`, `lane(x, pool)` | a participant, and a subdivision of a participant |
| `link(source, target, 'label')` | an arrow between two elements; the label is mandatory, use `''` when there is none |
| `node(x)` | a node without a precise type |
| `task(x)` | a task without a precise kind |
| `service_task(x)`, `user_task(x)`, `receive_task(x)`, `business_rule_task(x)`, `script_task(x)`, `send_task(x)`, `manual_task(x)`, `undefined_task(x)` | tasks of a given kind |
| `subprocess(x)`, `callActivity(x)`, `eventSubprocess(x)`, `transaction(x)` | other activities |
| `xor(x)`, `or(x)`, `and(x)` | exclusive, inclusive and parallel gateways |
| `catchEvent(x)`, `throwEvent(x)` | events received and emitted |
| `eventType(event, type)`, `eventType(event, type, detail)` | what triggers an event, see below |
| `attachedTo(event, activity)` | a boundary event: a catch event on the border of an activity |
| `nonInterrupting(event)` | the activity goes on when the boundary event occurs |
| `compensates(handler, activity)` | `handler` undoes the work of `activity` |
| `calls(callActivity, process)` | the called process: a pool of the diagram, or the id of a process defined elsewhere |
| `dataObject(x)`, `dataStore(x)` | temporary and persistent data |
| `documentation(node, 'text')` | explains a node: not drawn, written as its BPMN `<documentation>` |
| `documentation(predicate, 'text')` | explains a predicate: written as the description of its decision or input data in DMN |

The declaration of a node takes the lane holding it as a second argument: `user_task(pay, sales).` Without a lane, it is written `user_task(pay).` A boundary event is in the lane of its activity, no need to state it.

A business rule is described by a rule and a fact, which are not drawn but can be queried:

| Predicate | Meaning |
| --- | --- |
| `business_rule(rule, X, ...)` | `X` and the other arguments comply with the rule, up to 20 arguments in all |
| `documentation(rule, 'text')` | the intent of the rule in natural language, it is mandatory |
| `applies(rule, task)` | the `business_rule_task` that applies the rule |

```prolog
applies(order_can_ship, check_order).
documentation(order_can_ship, 'Never ship an order that is unpaid or that the warehouse cannot fulfil.').
business_rule(order_can_ship, O) :-
  order(O), paid(O), in_stock(O).
```

Any other fact, such as `order(o1).`, is not drawn but can be queried.

Part of the diagram is deduced from the links:

- a `node` or a `task` with no incoming link becomes a start event, and one with no outgoing link becomes an end event, unless it is linked to data. Tasks of a given kind always stay tasks;
- a link is a sequence flow within a pool, a message flow between two pools, and an association when it involves data.

The drawing follows the order of the facts: pools and lanes from top to bottom, and the first branch of a gateway on the same row. Quote the names to get readable labels: `service_task('Check the order').`

### Events

| Type | Detail | Where |
| --- | --- | --- |
| `message`, `signal` | name | anywhere |
| `timer` | ISO 8601 duration (`'PT15M'`), date or cycle | start, catch, boundary |
| `conditional` | condition | start, catch, boundary |
| `escalation` | name | throw, end, boundary |
| `compensation` | activity to compensate | throw, end, boundary |
| `error` | name | end, boundary |
| `terminate` | | end |
| `cancel` | | boundary of a transaction |

```prolog
% the payment is interrupted after 15 minutes
user_task(pay).
catchEvent(too_late).
attachedTo(too_late, pay).
eventType(too_late, timer, 'PT15M').
link(too_late, payment_failed, '').

% and refunded if it has to be undone
service_task(refund).
compensates(refund, pay).
```

A boundary event is placed in the lane of its activity. A compensation handler has no link: the boundary event that leads to it is added to the diagram when it is not in the facts.

The full vocabulary is documented in the comments of [`bpmn.pl`](bpmn.pl).

## Validation

`Interpreter` and `Generate` both look for solutions to `error(Kind, X)`, defined in `bpmn.pl`. If there are any, they return an error that lists them all.

| Errors | Cause |
| --- | --- |
| `bad_format`, `unknown_reference` | wrong number of arguments, undeclared element |
| `not_reachable` | node without any link |
| `pool_member_not_lane`, `lane_member_not_node`, `node_with_members`, `several_parents` | invalid nesting |
| `link_on_lane`, `sequence_on_pool`, `message_on_gateway` | link that BPMN does not allow |
| `bad_data_link`, `catch_event_reads_data`, `throw_event_writes_data` | invalid use of data |
| `unknown_event_type`, `bad_event_type` | unknown type, or not allowed for this event |
| `bad_attachment`, `boundary_without_type`, `sequence_to_boundary`, `bad_non_interrupting` | invalid boundary event |
| `bad_compensation`, `compensation_in_flow` | invalid compensation |
| `bad_call` | call from something else than a call activity, or to several processes |
| `documentation_without_node` | documentation of something else than a node, a business rule or a predicate |
| `bad_documentation` | the text of a documentation is not a quoted atom |
| `business_rule_unapplied` | business rule that no task applies |
| `business_rule_undocumented` | business rule without documentation |

## Querying the model

From Go, with the interpreter returned by `Interpreter`:

```go
solutions, err := interpreter.Query(`startEvent(X).`)
if err != nil {
	log.Fatal(err)
}
defer solutions.Close()
for solutions.Next() {
	var s struct{ X string }
	if err := solutions.Scan(&s); err != nil {
		log.Fatal(err)
	}
	fmt.Println(s.X)
}
```

This interpreter ignores `table` directives, so a recursive query such as `reachable/2` may not terminate when the diagram contains a loop. Use SWI-Prolog for those:

```sh
swipl bpmn.pl examples/simple.pl
```

```prolog
?- error(Kind, X).                % the errors of the diagram
?- reachable(order_received, X).  % everything that follows order_received
?- startEvent(X).                 % the starting points
```

The file can also contain rules, such as the condition of a gateway. They are not drawn, but they can be queried: see the end of [`examples/simple.pl`](examples/simple.pl).

## Decisions

`specs dmn <file.pl> <business_rule>...` describes business rules as DMN 1.3, diagram included:

- each predicate defined by rules is a decision, with a table: a line per clause;
- a goal is a column, its cell being `true`, `false` when negated, `-` when unused;
- a comparison heads its column with the variable and puts the test in the cell: `Age` and `>= 18`;
- a goal only giving a value (reading facts, or `is` on a new variable) is no column: the whole clause is kept in the description of its line;
- the comparisons and calculations are also written next to the decision, as a text annotation;
- each predicate made of facts only is input data;
- the `label` of a decision or input data is the goal that queries it.

The input expressions are Prolog goals, not FEEL: the document can be read and drawn by DMN tools, not executed by a DMN engine.

## Examples

| File | Content |
| --- | --- |
| `examples/simple.pl` | an order that is checked, then shipped or refused |
| `examples/newsletter.pl` | user management: a user subscribes to a newsletter |
| `examples/loan.pl` | bank: a loan is granted according to the age and the income, with arithmetic |
| `examples/events.pl` | an online booking: kinds of tasks, timers, errors, compensation and calls |
| `examples/facts.pl` | this project described by itself: its diagram and the formal definition of each step (in French) |
| `examples/invalid.pl` | an invalid diagram that triggers every error |

## How it works

```
Interpreter: facts + bpmn.pl ──> error(Kind, X) ──> interpreter, or an error

Generate:    facts ──> Interpreter ──> lexer ──> parser ──> bpmn.Build ──> bpmn.GenerateXML ──> XML
                                       tokens    terms      graph          XML + layout
```

| Path | Role |
| --- | --- |
| `specs.go` | public API: `Interpreter` and `Generate` |
| `bpmn.pl` | BPMN vocabulary and validity rules |
| `lexer/` | splits the text into tokens |
| `parser/` | builds the facts, rules, directives and comments |
| `bpmn/bpmn.go` | converts the facts into a graph and checks the references |
| `bpmn/xml.go` | generates the BPMN 2.0 document |
| `bpmn/events.go` | event types, boundary events, compensation and calls |
| `bpmn/layout.go` | places the elements: columns follow the flow, each lane has at least one row, data is next to the task that uses it |
| `bpmn/route.go` | draws the links around the elements |
| `bpmn/labels.go` | places the labels where they hide the least |

The same facts always produce the same XML.

```sh
go test ./...
```

## Limitations

- `Generate` only reads a subset of the Prolog syntax: no lists, operators or nested terms.
- Subprocesses and transactions are drawn collapsed: their content cannot be described.
- Link events are not supported.
