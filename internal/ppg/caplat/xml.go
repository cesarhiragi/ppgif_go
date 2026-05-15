package caplat

import (
	"encoding/xml"
	"io"
	"strings"
)

type XMLNode struct {
	Name     string
	Attrs    map[string]string
	Text     string
	Children map[string][]*XMLNode
}

func ParseXML(decoder *xml.Decoder) (*XMLNode, error) {

	for {
		token, err := decoder.Token()
		if err != nil {
			return nil, err
		}

		switch se := token.(type) {

		case xml.StartElement:
			return parseElement(decoder, se)
		}
	}
}

func parseElement(
	decoder *xml.Decoder,
	start xml.StartElement,
) (*XMLNode, error) {

	node := &XMLNode{
		Name:     start.Name.Local,
		Attrs:    map[string]string{},
		Children: map[string][]*XMLNode{},
	}

	// atributos
	for _, attr := range start.Attr {
		node.Attrs[attr.Name.Local] = attr.Value
	}

	var textBuilder strings.Builder

	for {

		token, err := decoder.Token()

		if err != nil {

			if err == io.EOF {
				break
			}

			return nil, err
		}

		switch t := token.(type) {

		case xml.StartElement:

			child, err := parseElement(decoder, t)
			if err != nil {
				return nil, err
			}

			node.Children[child.Name] = append(
				node.Children[child.Name],
				child,
			)

		case xml.CharData:

			text := strings.TrimSpace(string(t))

			if text != "" {
				textBuilder.WriteString(text)
			}

		case xml.EndElement:

			if t.Name.Local == start.Name.Local {

				node.Text = textBuilder.String()

				return node, nil
			}
		}
	}

	return node, nil
}

func (n *XMLNode) Get(name string) *XMLNode {

	children := n.Children[name]

	if len(children) == 0 {
		return nil
	}

	return children[0]
}

func (n *XMLNode) Gets(name string) []*XMLNode {
	return n.Children[name]
}

func (n *XMLNode) FindAll(tag string) []*XMLNode {

	var result []*XMLNode

	n.findAllRecursive(tag, &result)

	return result
}

func (n *XMLNode) findAllRecursive(
	tag string,
	result *[]*XMLNode,
) {

	if n.Name == tag {
		*result = append(*result, n)
	}

	for _, children := range n.Children {

		for _, child := range children {
			child.findAllRecursive(tag, result)
		}
	}
}
