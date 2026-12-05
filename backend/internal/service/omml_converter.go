package service

import (
	"encoding/xml"
	"io"
	"strings"
)

type xmlNode struct {
	XMLName xml.Name
	Attrs   []xml.Attr `xml:",any,attr"`
	Content string     `xml:",chardata"`
	Nodes   []xmlNode  `xml:",any"`
}

func (n *xmlNode) attr(local string) string {
	for _, a := range n.Attrs {
		if a.Name.Local == local {
			return a.Value
		}
	}
	return ""
}

func (n *xmlNode) child(local string) *xmlNode {
	for i := range n.Nodes {
		if n.Nodes[i].XMLName.Local == local {
			return &n.Nodes[i]
		}
	}
	return nil
}

func (n *xmlNode) children(local string) []*xmlNode {
	var out []*xmlNode
	for i := range n.Nodes {
		if n.Nodes[i].XMLName.Local == local {
			out = append(out, &n.Nodes[i])
		}
	}
	return out
}

var ommlSymbolMap = map[string]string{
	"−": "-", "–": "-", "×": `\times `, "÷": `\div `, "⋅": `\cdot `, "∙": `\cdot `, "·": `\cdot `,
	"∘": `\circ `, "±": `\pm `, "∓": `\mp `, "≤": `\le `, "≥": `\ge `, "≠": `\neq `,
	"≈": `\approx `, "≡": `\equiv `, "∞": `\infty `, "∑": `\sum `, "∏": `\prod `, "∫": `\int `,
	"∮": `\oint `, "∂": `\partial `, "∇": `\nabla `, "°": `^{\circ}`, "→": `\to `, "←": `\leftarrow `,
	"↔": `\leftrightarrow `, "⇒": `\Rightarrow `, "⇐": `\Leftarrow `, "⇔": `\Leftrightarrow `,
	"∈": `\in `, "∉": `\notin `, "⊂": `\subset `, "⊃": `\supset `, "⊆": `\subseteq `, "⊇": `\supseteq `,
	"∪": `\cup `, "∩": `\cap `, "√": `\sqrt`, "π": `\pi `, "α": `\alpha `, "β": `\beta `,
	"γ": `\gamma `, "δ": `\delta `, "θ": `\theta `, "λ": `\lambda `, "μ": `\mu `, "σ": `\sigma `,
	"φ": `\phi `, "ω": `\omega `, "Δ": `\Delta `, "Σ": `\Sigma `, "Ω": `\Omega `,
}

func convertOMMLNodeToLaTeX(node *xmlNode) string {
	if node == nil {
		return ""
	}
	switch node.XMLName.Local {
	case "oMathPara":
		var parts []string
		for i := range node.Nodes {
			if node.Nodes[i].XMLName.Local == "oMath" {
				if l := strings.TrimSpace(convertOMMLNodeToLaTeX(&node.Nodes[i])); l != "" {
					parts = append(parts, "$$"+l+"$$")
				}
			}
		}
		return strings.Join(parts, " ")
	case "oMath":
		var b strings.Builder
		for i := range node.Nodes {
			b.WriteString(convertOMMLNodeToLaTeX(&node.Nodes[i]))
		}
		return strings.TrimSpace(b.String())
	case "r":
		var b strings.Builder
		for _, t := range node.children("t") {
			b.WriteString(replaceOMMLSymbols(t.Content))
		}
		return b.String()
	case "t":
		return replaceOMMLSymbols(node.Content)
	case "f":
		num := convertOMMLChildren(node.child("num"))
		den := convertOMMLChildren(node.child("den"))
		return `\frac{` + num + `}{` + den + `}`
	case "sSup":
		e := convertOMMLChildren(node.child("e"))
		sup := convertOMMLChildren(node.child("sup"))
		return wrapGroup(e) + `^{` + sup + `}`
	case "sSub":
		e := convertOMMLChildren(node.child("e"))
		sub := convertOMMLChildren(node.child("sub"))
		return wrapGroup(e) + `_{` + sub + `}`
	case "sSubSup":
		e := convertOMMLChildren(node.child("e"))
		sub := convertOMMLChildren(node.child("sub"))
		sup := convertOMMLChildren(node.child("sup"))
		return wrapGroup(e) + `_{` + sub + `}^{` + sup + `}`
	case "rad":
		deg := convertOMMLChildren(node.child("deg"))
		e := convertOMMLChildren(node.child("e"))
		if strings.TrimSpace(deg) != "" {
			return `\sqrt[` + deg + `]{` + e + `}`
		}
		return `\sqrt{` + e + `}`
	case "d":
		beg := "("
		end := ")"
		if pr := node.child("dPr"); pr != nil {
			if bc := pr.child("begChr"); bc != nil && bc.attr("val") != "" {
				beg = bc.attr("val")
			}
			if ec := pr.child("endChr"); ec != nil && ec.attr("val") != "" {
				end = ec.attr("val")
			}
		}
		if beg == "{" {
			beg = `\{`
		}
		if end == "}" {
			end = `\}`
		}
		var items []string
		for _, e := range node.children("e") {
			items = append(items, convertOMMLChildren(e))
		}
		return `\left` + beg + strings.Join(items, ", ") + `\right` + end
	case "nary":
		op := `\sum`
		if pr := node.child("naryPr"); pr != nil {
			if ch := pr.child("chr"); ch != nil && ch.attr("val") != "" {
				op = replaceOMMLSymbols(ch.attr("val"))
			}
		}
		sub := convertOMMLChildren(node.child("sub"))
		sup := convertOMMLChildren(node.child("sup"))
		e := convertOMMLChildren(node.child("e"))
		res := op
		if sub != "" {
			res += `_{` + sub + `}`
		}
		if sup != "" {
			res += `^{` + sup + `}`
		}
		return res + " " + e
	case "m":
		var rows []string
		for _, mr := range node.children("mr") {
			var cols []string
			for _, e := range mr.children("e") {
				cols = append(cols, convertOMMLChildren(e))
			}
			rows = append(rows, strings.Join(cols, " & "))
		}
		return `\begin{matrix}` + strings.Join(rows, ` \\ `) + `\end{matrix}`
	default:
		return convertOMMLChildren(node)
	}
}

func convertOMMLChildren(node *xmlNode) string {
	if node == nil {
		return ""
	}
	var b strings.Builder
	for i := range node.Nodes {
		b.WriteString(convertOMMLNodeToLaTeX(&node.Nodes[i]))
	}
	return strings.TrimSpace(b.String())
}

func replaceOMMLSymbols(s string) string {
	for k, v := range ommlSymbolMap {
		s = strings.ReplaceAll(s, k, v)
	}
	return s
}

func wrapGroup(s string) string {
	trimmed := strings.TrimSpace(s)
	if len([]rune(trimmed)) <= 1 {
		return trimmed
	}
	return `{` + trimmed + `}`
}

func parseXMLTree(r io.Reader) (*xmlNode, error) {
	dec := xml.NewDecoder(r)
	var root xmlNode
	if err := dec.Decode(&root); err != nil {
		return nil, err
	}
	return &root, nil
}
