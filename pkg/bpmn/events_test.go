package bpmn

import (
	"strings"
	"testing"
)

func expect(t *testing.T, facts string, wants ...string) {
	t.Helper()
	out, err := generate(t, facts)
	if err != nil {
		t.Fatalf("%s: %v", facts, err)
	}
	for _, want := range wants {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s in\n%s", want, out)
		}
	}
}

func TestTaskKinds(t *testing.T) {
	for kind, tag := range map[string]string{
		"service_task": "serviceTask", "user_task": "userTask", "receive_task": "receiveTask",
		"business_rule_task": "businessRuleTask", "script_task": "scriptTask", "send_task": "sendTask",
		"manual_task": "manualTask", "undefined_task": "task",
	} {
		want := `<bpmn:` + tag + ` id="a"`
		// a stated kind is kept at the end of the flow, and wins over task/1
		expect(t, `node(s). link(s, a). `+kind+`(a). task(a).`, want)
		expect(t, `node(s). link(s, a). task(a). `+kind+`(a).`, want)
	}
}

func TestEventTypes(t *testing.T) {
	const flow = `catchEvent(s). task(a). throwEvent(e). link(s, a). link(a, e). `
	for fact, want := range map[string]string{
		`eventType(s, message, 'New order').`: `messageRef="Message_New_order"`,
		`eventType(s, signal, go).`:           `signalRef="Signal_go"`,
		`eventType(s, timer, 'PT1H').`:        `<bpmn:timeDuration xsi:type="bpmn:tFormalExpression">PT1H<`,
		`eventType(s, timer, 'R3/PT1H').`:     `<bpmn:timeCycle `,
		`eventType(s, timer, '2026-12-29').`:  `<bpmn:timeDate `,
		`eventType(s, timer).`:                `<bpmn:timerEventDefinition id="EventType_s">`,
		`eventType(s, conditional, 'x > 1').`: `<bpmn:condition xsi:type="bpmn:tFormalExpression">x &gt; 1<`,
		`eventType(e, error, oops).`:          `<bpmn:error id="Error_oops" name="oops"`,
		`eventType(e, escalation, help).`:     `escalationRef="Escalation_help"`,
		`eventType(e, compensation, a).`:      `activityRef="a"`,
		`eventType(e, terminate).`:            `<bpmn:terminateEventDefinition `,
	} {
		expect(t, flow+fact, want)
	}
	// the type tells that a node is an event, even when it is linked to data
	expect(t, `node(s). task(a). link(s, a). dataObject(d). link(s, d). eventType(s, message).`, `<bpmn:startEvent id="s"`)
}

func TestBoundaryEvents(t *testing.T) {
	const facts = `pool(p). lane(l). memberOf(p, l). memberOf(l, s). memberOf(l, a). memberOf(l, e).
		node(s). task(a). node(e). link(s, a). catchEvent(late). attachedTo(late, a). link(late, e). eventType(late, timer).`
	expect(t, facts, `<bpmn:boundaryEvent id="late" name="late" attachedToRef="a">`, `<bpmn:task id="a"`, `<bpmn:flowNodeRef>late<`)
	expect(t, facts+`nonInterrupting(late).`, `cancelActivity="false"`)
}

func TestCompensation(t *testing.T) {
	const facts = `node(s). task(a). task(undo). node(e). link(s, a). link(a, e). compensates(undo, a).`
	expect(t, facts, `isForCompensation="true"`, `<bpmn:boundaryEvent id="Compensation_a" attachedToRef="a">`,
		`sourceRef="Compensation_a" targetRef="undo"`)
	expect(t, facts+`catchEvent(c). attachedTo(c, a). eventType(c, compensation).`, `sourceRef="c" targetRef="undo"`)
}

func TestCalls(t *testing.T) {
	const facts = `node(s). callActivity(a). link(s, a). `
	expect(t, facts+`calls(a, 'issue ticket').`, `calledElement="issue_ticket"`)
	expect(t, facts+`pool(p). lane(l). memberOf(p, l). calls(a, p).`, `calledElement="Process_p"`)
}

func TestInvalidEvents(t *testing.T) {
	const flow = `node(s). task(a). node(e). xor(x). link(s, a). link(a, x). link(x, e). catchEvent(c). `
	for _, facts := range []string{
		`eventType(a, message).`,
		`eventType(s, phone).`,
		`eventType(ghost, message).`,
		`attachedTo(c, x).`,
		`attachedTo(s, a).`,
		`attachedTo(c, a). link(a, c).`,
		`nonInterrupting(c).`,
		`compensates(a, a).`,
		`compensates(x, a).`,
		`task(undo). compensates(undo, a). link(a, undo).`,
		`calls(a, p).`,
	} {
		if _, err := generate(t, flow+facts); err == nil {
			t.Errorf("no error for %s", facts)
		}
	}
}
