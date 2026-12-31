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
pool(shop). pool(bank). lane(sales). lane(stock). lane(desk).
memberOf(shop, sales). memberOf(shop, stock). memberOf(bank, desk).
node(start). task(order). xor(check). and(split). or(merge).
subprocess(pack). callActivity(ship). transaction(refund). eventSubprocess(cancel).
catchEvent(wait). throwEvent(done). dataObject(invoice). dataStore(db).
node(receive). task(pay). node(paid).
memberOf(sales, start). memberOf(sales, order). memberOf(sales, check). memberOf(sales, invoice).
memberOf(stock, split). memberOf(stock, merge). memberOf(stock, pack). memberOf(stock, ship).
memberOf(stock, refund). memberOf(stock, cancel). memberOf(stock, wait). memberOf(stock, done). memberOf(stock, db).
memberOf(desk, receive). memberOf(desk, pay). memberOf(desk, paid).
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
		`node(a). lane(l). lane(m). memberOf(l, a). memberOf(m, a).`,
		`subprocess(s). task(a). memberOf(s, a).`,
	} {
		if _, err := generate(t, facts); err == nil {
			t.Errorf("no error for %s", facts)
		}
	}
}
