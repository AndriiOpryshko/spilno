package pdfpages

// pdfcpu copies everything a page refers to. A link to another page, or one resource dictionary shared by all pages,
// would carry the other documents of the file into the new one, so the kept pages are cut loose first.

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"slices"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var (
	// What draws a page. Anything else (threads, thumbnails, metadata, actions, private data) is left behind.
	pageKeys = []string{"Type", "Parent", "MediaBox", "CropBox", "BleedBox", "TrimBox", "ArtBox", "Rotate", "UserUnit", "Contents", "Resources", "Annots", "Group", "Tabs"}
	// What draws an annotation: no destination, action, parent, reply or attached file.
	annotationKeys = []string{"Type", "Subtype", "Rect", "AP", "AS", "F", "Border", "BS", "BE", "C", "IC", "CA", "ca", "Contents", "OC", "DA", "DS", "Q", "L", "LE", "Vertices", "InkList", "QuadPoints", "Name", "M", "NM"}
	visibleKinds   = []string{"Text", "FreeText", "Line", "Square", "Circle", "Polygon", "PolyLine", "Highlight", "Underline", "Squiggly", "StrikeOut", "Stamp", "Caret", "Ink", "Widget", "Watermark"}
	// Inside resources and appearances.
	droppedKeys = []string{"Metadata", "PieceInfo", "OPI", "Alternates", "StructParent", "StructParents", "AF", "Ref"}

	// endsName are PDF's white space and delimiters.
	endsName = [256]bool{0: true, '\t': true, '\n': true, '\f': true, '\r': true, ' ': true,
		'(': true, ')': true, '<': true, '>': true, '[': true, ']': true, '{': true, '}': true, '/': true, '%': true}
)

var errTooDeep = errors.New("pdfpages: resources nested too deeply")

// maxDepth bounds the walk of resources that refer to one another.
const maxDepth = 50

type walk struct {
	doc  *model.Context
	seen map[int]bool
	// drawn are the names a form, pattern or font takes from the resources around it, by its object number.
	drawn map[int][]string
}

// detach leaves the pages first..last referring only to what they draw, and every other page empty.
func detach(ctx context.Context, doc *model.Context, first, last int) error {
	w := walk{doc: doc, seen: map[int]bool{}, drawn: map[int][]string{}}
	var parents []types.Object
	for n := 1; n <= doc.PageCount; n++ {
		page, _, inherited, err := doc.PageDict(ctx, n, false)
		if err != nil {
			return err
		}
		if n < first || n > last {
			keep(page, []string{"Type", "Parent", "MediaBox"})
			continue
		}
		keep(page, pageKeys)
		used, err := w.drawnByPage(page)
		if err != nil {
			return err
		}
		resources := types.Dict{}
		if inherited.Resources != nil {
			resources = inherited.Resources.Clone().(types.Dict)
		}
		if page["Resources"], err = w.prune(resources, used, 0); err != nil {
			return err
		}
		// ExtractPages copies them whole, so what may not come along is dropped from them here.
		for _, key := range []string{"Contents", "Group"} {
			if err := w.object(page[key], 0); err != nil {
				return err
			}
		}
		if err := w.annotations(page); err != nil {
			return err
		}
		parents = append(parents, page["Parent"])
	}
	// Each kept page now has its own resources; what the page tree would add to them goes.
	for _, parent := range parents {
		for range maxDepth {
			node, err := doc.DereferenceDict(parent)
			if err != nil {
				return err
			}
			if node == nil {
				break
			}
			node.Delete("Resources")
			parent = node["Parent"]
		}
	}
	doc.Form, doc.Names = nil, nil
	return w.carryLayers(ctx, first)
}

func keep(d types.Dict, keys []string) {
	for k := range d {
		if !slices.Contains(keys, k) {
			delete(d, k)
		}
	}
}

// names are the name tokens of a content stream. It may take too many, never too few.
func names(content []byte) map[string]bool {
	out, escaped := map[string]bool{}, map[string]bool{}
	// One token at a time: a small file can inflate to tens of millions of them. By hand, because a regexp takes most
	// of the child's time on such a file.
	for at := bytes.IndexByte(content, '/'); at >= 0; at = bytes.IndexByte(content, '/') {
		content = content[at+1:]
		n := 0
		for n < len(content) && !endsName[content[n]] {
			n++
		}
		token := content[:n]
		content = content[n:]
		switch {
		case n == 0:
		case bytes.IndexByte(token, '#') < 0:
			if !out[string(token)] {
				out[string(token)] = true
			}
		case !escaped[string(token)]:
			escaped[string(token)] = true
			out[decoded(string(token))] = true
		}
	}
	return out
}

func decoded(name string) string {
	if d, err := types.DecodeName(name); err == nil {
		return d
	}
	return name
}

// prune is resources with only the used names of each category.
func (w walk) prune(resources types.Dict, used map[string]bool, depth int) (types.Dict, error) {
	if depth > maxDepth {
		return nil, errTooDeep
	}
	if err := w.inherited(resources, used); err != nil {
		return nil, err
	}
	// Content never names the colour spaces that stand in for the device ones.
	for _, name := range []string{"DefaultGray", "DefaultRGB", "DefaultCMYK"} {
		used[name] = true
	}
	out := types.Dict{}
	for category, o := range resources {
		if category == "ProcSet" {
			continue // an obsolete array of operator set names
		}
		entries, err := w.doc.DereferenceDict(o)
		if err != nil {
			return nil, err
		}
		kept := types.Dict{}
		for key, v := range entries {
			if used[decoded(key)] {
				kept[key] = v
				if err := w.object(v, depth+1); err != nil {
					return nil, err
				}
			}
		}
		out[category] = kept
	}
	return out, nil
}

// drawnByPage are the names the page's content and the appearances of its annotations take from its resources. Each
// stream is scanned by itself: the library's joined content would read the end of one and the start of the next as one.
func (w walk) drawnByPage(page types.Dict) (map[string]bool, error) {
	contents, err := w.doc.Dereference(page["Contents"])
	if err != nil {
		return nil, err
	}
	streams, several := contents.(types.Array)
	if !several {
		streams = types.Array{page["Contents"]}
	}
	used, err := w.namesIn(streams)
	if err != nil {
		return nil, err
	}
	annotations, err := w.doc.DereferenceArray(page["Annots"])
	if err != nil {
		return nil, err
	}
	for _, a := range annotations {
		annotation, err := w.doc.DereferenceDict(a)
		if err != nil {
			return nil, err
		}
		appearances, err := w.doc.DereferenceDict(annotation["AP"])
		if err != nil {
			return nil, err
		}
		for _, o := range appearances {
			// One stream, or one for each state.
			value, err := w.doc.Dereference(o)
			if err != nil {
				return nil, err
			}
			states := []types.Object{o}
			if d, ok := value.(types.Dict); ok {
				states = slices.Collect(maps.Values(d))
			}
			for _, state := range states {
				drawn, err := w.drawnBy(state)
				if err != nil {
					return nil, err
				}
				for _, name := range drawn {
					used[name] = true
				}
			}
		}
	}
	return used, nil
}

func (w walk) namesIn(streams []types.Object) (map[string]bool, error) {
	found := map[string]bool{}
	for _, s := range streams {
		if s == nil {
			continue // a page without content
		}
		sd, _, err := w.doc.DereferenceStreamDict(s)
		if err != nil {
			return nil, err
		}
		if sd == nil {
			continue
		}
		if err := w.doc.DecodeStream(sd); err != nil {
			return nil, err
		}
		maps.Copy(found, names(sd.Content))
	}
	return found, nil
}

// inherited adds to used the names of whatever draws with these resources for want of its own: a form, a pattern, the
// glyphs of a Type 3 font, the soft mask of a graphics state. Each name is followed once, however long the chain.
func (w walk) inherited(resources types.Dict, used map[string]bool) error {
	byName := map[string][]types.Object{}
	for _, category := range []string{"XObject", "Pattern", "Font", "ExtGState"} {
		entries, err := w.doc.DereferenceDict(resources[category])
		if err != nil {
			return err
		}
		for key, o := range entries {
			byName[decoded(key)] = append(byName[decoded(key)], o)
		}
	}
	queue := slices.Collect(maps.Keys(used))
	for len(queue) > 0 {
		name := queue[len(queue)-1]
		queue = queue[:len(queue)-1]
		for _, o := range byName[name] {
			drawn, err := w.drawnBy(o)
			if err != nil {
				return err
			}
			for _, n := range drawn {
				if !used[n] {
					used[n] = true
					queue = append(queue, n)
				}
			}
		}
	}
	return nil
}

// drawnBy are the names o takes from the resources around it: none for one with its own, an image, a shading pattern,
// a font that is not of Type 3 or a graphics state without a mask.
func (w walk) drawnBy(o types.Object) ([]string, error) {
	ref, indirect := o.(types.IndirectRef)
	if indirect {
		if names, ok := w.drawn[ref.ObjectNumber.Value()]; ok {
			return names, nil
		}
	}
	value, err := w.doc.Dereference(o)
	if err != nil {
		return nil, err
	}
	var streams []types.Object
	switch value := value.(type) {
	case types.StreamDict: // a form or a tiling pattern
		if s := value.NameEntry("Subtype"); value.Dict["Resources"] == nil && (s == nil || *s == "Form") {
			streams = []types.Object{o}
		}
	case types.Dict: // a font or a graphics state
		mask, err := w.doc.Dereference(value["SMask"])
		if err != nil {
			return nil, err
		}
		if mask, ok := mask.(types.Dict); ok { // otherwise the name None, or no mask
			return w.drawnBy(mask["G"])
		}
		if s := value.NameEntry("Subtype"); s != nil && *s == "Type3" && value["Resources"] == nil {
			procs, err := w.doc.DereferenceDict(value["CharProcs"])
			if err != nil {
				return nil, err
			}
			streams = slices.Collect(maps.Values(procs))
		}
	}
	found, err := w.namesIn(streams)
	if err != nil {
		return nil, err
	}
	out := slices.Collect(maps.Keys(found))
	if indirect {
		w.drawn[ref.ObjectNumber.Value()] = out
	}
	return out, nil
}

// object prunes the resources of whatever o leads to: a form, a pattern, a soft mask, a Type 3 font, an appearance.
func (w walk) object(o types.Object, depth int) error {
	if depth > maxDepth {
		return errTooDeep
	}
	if ref, ok := o.(types.IndirectRef); ok {
		nr := ref.ObjectNumber.Value()
		if w.seen[nr] {
			return nil
		}
		w.seen[nr] = true
		var err error
		if o, err = w.doc.Dereference(ref); err != nil {
			return err
		}
	}
	switch o := o.(type) {
	case types.Array:
		for _, v := range o {
			if err := w.object(v, depth+1); err != nil {
				return err
			}
		}
	case types.Dict:
		return w.dict(o, nil, depth)
	case types.StreamDict:
		return w.dict(o.Dict, &o, depth)
	}
	return nil
}

func (w walk) dict(d types.Dict, stream *types.StreamDict, depth int) error {
	for _, k := range droppedKeys {
		delete(d, k)
	}
	if own := d["Resources"]; own != nil {
		resources, err := w.doc.DereferenceDict(own)
		if err != nil {
			return err
		}
		used := map[string]bool{}
		streams := []*types.StreamDict{stream}
		if procs, err := w.doc.DereferenceDict(d["CharProcs"]); err != nil {
			return err
		} else {
			for _, p := range procs {
				sd, _, err := w.doc.DereferenceStreamDict(p)
				if err != nil {
					return err
				}
				streams = append(streams, sd)
			}
		}
		for _, sd := range streams {
			if sd == nil {
				continue
			}
			if err := w.doc.DecodeStream(sd); err != nil {
				return err
			}
			for name := range names(sd.Content) {
				used[name] = true
			}
		}
		if d["Resources"], err = w.prune(resources, used, depth+1); err != nil {
			return err
		}
	}
	for k, v := range d {
		if k == "Resources" || k == "Parent" {
			continue
		}
		if err := w.object(v, depth+1); err != nil {
			return err
		}
	}
	return nil
}

// annotations keeps the visible ones of a page, with only what draws them.
func (w walk) annotations(page types.Dict) error {
	all, err := w.doc.DereferenceArray(page["Annots"])
	if err != nil {
		return err
	}
	out := types.Array{}
	for _, o := range all {
		d, err := w.doc.DereferenceDict(o)
		if err != nil {
			return err
		}
		kind := d.NameEntry("Subtype")
		if kind == nil || !slices.Contains(visibleKinds, *kind) {
			continue
		}
		if *kind == "Widget" {
			if err := w.shownWithoutForm(d); err != nil {
				return err
			}
		}
		keep(d, annotationKeys)
		if err := w.dict(d, nil, 0); err != nil {
			return err
		}
		out = append(out, o)
	}
	delete(page, "Annots")
	if len(out) > 0 {
		page["Annots"] = out
	}
	return nil
}

var errFormOnly = errors.New("pdfpages: a field's value is drawn from the form")

// shownWithoutForm refuses a field whose value a viewer draws from the form's definition, which does not come along:
// one with no appearance of its own, or one the form says to draw anew.
func (w walk) shownWithoutForm(widget types.Dict) error {
	var kind *string
	var value types.Object
	for field, depth := widget, 0; field != nil; depth++ {
		if depth > maxDepth {
			return errTooDeep
		}
		if kind == nil {
			kind = field.NameEntry("FT")
		}
		if value == nil {
			var err error
			if value, err = w.doc.Dereference(field["V"]); err != nil {
				return err
			}
		}
		var err error
		if field, err = w.doc.DereferenceDict(field["Parent"]); err != nil {
			return err
		}
	}
	switch v := value.(type) {
	case nil:
		return nil
	case types.Name:
		if v == "Off" {
			return nil
		}
	case types.StringLiteral:
		if v == "" {
			return nil
		}
	case types.HexLiteral:
		if v == "" {
			return nil
		}
	case types.Array:
		if len(v) == 0 {
			return nil
		}
	}
	if kind != nil && *kind == "Sig" {
		return nil // without an appearance there is nothing to see
	}
	catalog, err := w.doc.Catalog()
	if err != nil {
		return err
	}
	form, err := w.doc.DereferenceDict(catalog["AcroForm"])
	if err != nil {
		return err
	}
	if anew := form.BooleanEntry("NeedAppearances"); anew != nil && *anew {
		return errFormOnly
	}
	shown, err := w.appearanceShown(widget)
	if err != nil || shown {
		return err
	}
	return errFormOnly
}

// appearanceShown says whether the widget has a normal appearance, for its current state when it has several.
func (w walk) appearanceShown(widget types.Dict) (bool, error) {
	appearances, err := w.doc.DereferenceDict(widget["AP"])
	if err != nil {
		return false, err
	}
	normal, err := w.doc.Dereference(appearances["N"])
	if err != nil {
		return false, err
	}
	if states, several := normal.(types.Dict); several {
		state := widget.NameEntry("AS")
		if state == nil {
			return false, nil
		}
		if normal, err = w.doc.Dereference(states[*state]); err != nil {
			return false, err
		}
	}
	_, stream := normal.(types.StreamDict)
	return stream, nil
}
