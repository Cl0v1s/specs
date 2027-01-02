package bpmn

import (
	"os"
	"strings"
	"testing"

	"github.com/Cl0v1s/specs/pkg/lexer"
	"github.com/Cl0v1s/specs/pkg/parser"
)

func generate(t *testing.T, facts string) (string, error) {
	t.Helper()
	stream := lexer.Init().ParseBytes([]byte(facts))
	defer stream.Close()
	program, err := parser.Parse(stream)
	if err != nil {
		return "", err
	}
	nodes, err := Build(program)
	if err != nil {
		return "", err
	}
	out, err := GenerateXML(nodes, nil)
	return string(out), err
}

const fullExample = `
pool(shop). pool(bank). lane(sales, shop). lane(stock, shop). lane(desk, bank).
node(start, sales). task(order, sales). xor(check, sales). and(split, stock). or(merge, stock).
subprocess(pack, stock). callActivity(ship, stock). transaction(refund, stock). eventSubprocess(cancel, stock).
catchEvent(wait, stock). throwEvent(done, stock). dataObject(invoice, sales). dataStore(db, stock).
node(receive, desk). task(pay, desk). node(paid, desk).
link(start, order). link(order, check). link(check, split, 'in "stock" & paid'). link(check, order, 'retry').
link(split, pack). link(split, ship). link(pack, merge). link(ship, merge). link(merge, refund).
link(refund, wait). link(wait, done).
link(order, invoice). link(db, pack).
link(receive, pay). link(pay, paid). link(order, pay, 'payment').
`

func TestFullExample(t *testing.T) {
	out, err := generate(t, fullExample)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		`<bpmn:startEvent id="start"`, `<bpmn:task id="order"`, `<bpmn:exclusiveGateway id="check"`,
		`<bpmn:parallelGateway id="split"`, `<bpmn:inclusiveGateway id="merge"`, `<bpmn:subProcess id="pack"`,
		`<bpmn:callActivity id="ship"`, `<bpmn:transaction id="refund"`, `triggeredByEvent="true"`,
		`<bpmn:intermediateCatchEvent id="wait"`, `<bpmn:endEvent id="done"`,
		`<bpmn:dataObjectReference id="invoice"`, `<bpmn:dataStoreReference id="db"`,
		`<bpmn:participant id="shop" name="shop" processRef="Process_shop"`,
		`<bpmn:flowNodeRef>start</bpmn:flowNodeRef>`, `name="payment" sourceRef="order" targetRef="pay"`,
		`name="in &#34;stock&#34; &amp; paid"`,
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %s", want)
		}
	}
	if n := strings.Count(out, "<bpmn:messageFlow "); n != 1 {
		t.Errorf("got %d message flows, want 1", n)
	}
	if again, _ := generate(t, fullExample); again != out {
		t.Error("output is not deterministic")
	}
	if path := os.Getenv("BPMN_OUT"); path != "" {
		if err := os.WriteFile(path, []byte(out), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDuplicateLinks(t *testing.T) {
	out, err := generate(t, `node(a). node(b). link(a, b, 'x'). link(a, b, 'x').`)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(out, "<bpmn:sequenceFlow "); n != 1 {
		t.Errorf("got %d sequence flows, want 1", n)
	}
}

func TestInvalidGraphs(t *testing.T) {
	for _, facts := range []string{
		`node(a). lane(l). link(a, l).`,
		`dataObject(a). dataStore(b). link(a, b).`,
		`node(a, l). node(a, m). lane(l). lane(m).`,
		`subprocess(s). task(a, s).`,
	} {
		if _, err := generate(t, facts); err == nil {
			t.Errorf("no error for %s", facts)
		}
	}
}
