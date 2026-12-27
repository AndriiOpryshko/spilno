package pdfpages

// pdfcpu copies everything a page refers to. A link to another page, or one resource dictionary shared by all pages,
// would carry the other documents of the file into the new one, so the kept pages are cut loose first.

import (
	"bytes"
	"context"
	"errors"
	"maps"
	"regexp"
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

	nameToken = regexp.MustCompile(`/[^\x00\t\n\f\r ()<>\[\]{}/%]+`)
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
		content, err := doc.PageContent(page, n)
		if err != nil && !errors.Is(err, model.ErrNoContent) {
			return err
		}
		resources := types.Dict{}
		if inherited.Resources != nil {
			resources = inherited.Resources.Clone().(types.Dict)
		}
		if page["Resources"], err = w.prune(resources, names(content), 0); err != nil {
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
	out := map[string]bool{}
	// One token at a time: a small file can inflate to tens of millions of them.
	for at := nameToken.FindIndex(content); at != nil; at = nameToken.FindIndex(content) {
		token := content[at[0]+1 : at[1]]
		content = content[at[1]:]
		if bytes.IndexByte(token, '#') < 0 && out[string(token)] {
			continue
		}
		out[decoded(string(token))] = true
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

// inherited adds to used the names of whatever draws with these resources for want of its own: a form, a pattern, the
// glyphs of a Type 3 font. Each name is followed once, however long the chain.
func (w walk) inherited(resources types.Dict, used map[string]bool) error {
	byName := map[string][]types.Object{}
	for _, category := range []string{"XObject", "Pattern", "Font"} {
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

// drawnBy are the names o takes from the resources around it: none for one with its own, an image, a shading pattern
// or a font that is not of Type 3.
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
	case types.Dict: // a font
		if s := value.NameEntry("Subtype"); s != nil && *s == "Type3" && value["Resources"] == nil {
			procs, err := w.doc.DereferenceDict(value["CharProcs"])
			if err != nil {
				return nil, err
			}
			streams = slices.Collect(maps.Values(procs))
		}
	}
	found := map[string]bool{}
	for _, s := range streams {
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
