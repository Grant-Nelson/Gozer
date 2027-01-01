package ir

import (
	"go/token"
	"testing"

	"github.com/google/go-cmp/cmp"
)

type testNode struct {
	N string
	X *testNode
	Y *testNode
	S []*testNode
}

func (n *testNode) Pos() token.Pos  { return token.NoPos }
func (n *testNode) String() string  { return n.N }
func (n *testNode) ChildCount() int { return 2 + len(n.S) }

func (n *testNode) Children(yield ChildYield) {
	_ = YieldNode(&n.X, yield) &&
		YieldNode(&n.Y, yield) &&
		YieldSlice(&n.S, yield)
}

func (n *testNode) Clone(c *Cloner) Node {
	n2 := c.ShallowCopy(n)
	n2.X = c.Clone(n.X)
	n2.Y = c.Clone(n.Y)
	n2.S = c.CloneSlice(n.S)
	return n2
}

func createTestTree() *testNode {
	return &testNode{
		N: `Miller`,
		X: &testNode{N: `Mao`},
		Y: &testNode{N: `Avasarala`},
		S: []*testNode{
			{N: `Burton`},
			{N: `Holden`},
			{N: `Nagata`},
		},
	}
}

func walkStrings(root Node) []string {
	got := []string{}
	for n := range WalkNodes(root) {
		got = append(got, n.String())
	}
	return got
}

func Test_Walk_Basic(t *testing.T) {
	root := createTestTree()
	got := walkStrings(root)
	exp := []string{`Miller`, `Mao`, `Avasarala`, `Burton`, `Holden`, `Nagata`}
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		t.Errorf("Unexpected results:\n%s", diff)
	}
}

func Test_Walk_SetMao_Nil(t *testing.T) {
	root := createTestTree()
	for w := range Walk(root) {
		if n := w.Get(); n != nil && n.String() == `Mao` {
			w.Set(nil)
		}
	}
	got := walkStrings(root)
	exp := []string{`Miller`, `Avasarala`, `Burton`, `Holden`, `Nagata`}
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		t.Errorf("Unexpected results:\n%s", diff)
	}
}

func Test_Walk_SetHolden_Empty(t *testing.T) {
	root := createTestTree()
	for w := range Walk(root) {
		if n := w.Get(); n != nil && n.String() == `Holden` {
			w.Set()
		}
	}
	got := walkStrings(root)
	exp := []string{`Miller`, `Mao`, `Avasarala`, `Burton`, `Nagata`}
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		t.Errorf("Unexpected results:\n%s", diff)
	}
}

func Test_Walk_SetHolden_Extra(t *testing.T) {
	root := createTestTree()
	for w := range Walk(root) {
		if n := w.Get(); n != nil && n.String() == `Holden` {
			w.Set(&testNode{N: `Kamal`}, &testNode{N: `Draper`})
		}
	}
	got := walkStrings(root)
	exp := []string{`Miller`, `Mao`, `Avasarala`, `Burton`, `Kamal`, `Draper`, `Nagata`}
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		t.Errorf("Unexpected results:\n%s", diff)
	}
}

func Test_Walk_StopAtAvasarala(t *testing.T) {
	root := createTestTree()
	got := []string{}
	for w := range Walk(root) {
		if n := w.Get(); n != nil {
			got = append(got, n.String())
			if n.String() == `Avasarala` {
				break
			}
		}
	}
	exp := []string{`Miller`, `Mao`, `Avasarala`}
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		t.Errorf("Unexpected results:\n%s", diff)
	}
}

func Test_Walk_SkipMiller(t *testing.T) {
	root := createTestTree()
	got := []string{}
	for w := range Walk(root) {
		if n := w.Get(); n != nil {
			got = append(got, n.String())
			w.Skip = n.String() == `Miller`
		}
	}
	exp := []string{`Miller`}
	if diff := cmp.Diff(exp, got); len(diff) > 0 {
		t.Errorf("Unexpected results:\n%s", diff)
	}
}
