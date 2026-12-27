package pdfpages

// pdfcpu copies everything a page refers to. A link to another page, or one resource dictionary shared by all pages,
// would carry the other documents of the file into the new one, so the kept pages are cut loose first.

import (
	"context"
	"errors"
	"regexp"
	"slices"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

var (
	// What draws a page. Anything else (threads, thumbnails, metadata, actions, private data) is left behind.
	pageKeys = []string{"Type", "Parent", "MediaBox", "CropBox", "BleedBox", "TrimBox", "ArtBox", "Rotate", "UserUnit", "Contents", "Resources", "Annots", "Group", "Tabs"}
	// What draws an annotation: no destination, action, parent, reply or attached file.
	annotationKeys = []string{"Type", "Subtype", "Rect", "AP", "AS", "F", "Border", "BS", "BE", "C", "IC", "CA", "ca", "Contents", "DA", "DS", "Q", "L", "LE", "Vertices", "InkList", "QuadPoints", "Name", "M", "NM"}
	visibleKinds   = []string{"Text", "FreeText", "Line", "Square", "Circle", "Polygon", "PolyLine", "Highlight", "Underline", "Squiggly", "StrikeOut", "Stamp", "Caret", "Ink", "Widget", "Watermark"}
	// Inside resources and appearances.
	droppedKeys = []string{"Metadata", "PieceInfo", "OPI", "Alternates", "StructParent", "StructParents"}

	nameToken = regexp.MustCompile(`/[^\x00\t\n\f\r ()<>\[\]{}/%]+`)
)

var errTooDeep = errors.New("pdfpages: resources nested too deeply")

// maxDepth bounds the walk of resources that refer to one another.
const maxDepth = 50

type walk struct {
	doc  *model.Context
	seen map[int]bool
}

// detach leaves the pages first..last referring only to what they draw, and every other page empty.
func detach(ctx context.Context, doc *model.Context, first, last int) error {
	w := walk{doc: doc, seen: map[int]bool{}}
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
	return nil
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
	for _, token := range nameToken.FindAll(content, -1) {
		out[decoded(string(token[1:]))] = true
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
	// A form or a pattern without resources of its own draws with these: its names count too.
	for grew := true; grew; {
		grew = false
		for _, category := range []string{"XObject", "Pattern"} {
			entries, err := w.doc.DereferenceDict(resources[category])
			if err != nil {
				return nil, err
			}
			for key, o := range entries {
				if !used[decoded(key)] {
					continue
				}
				sd, _, err := w.doc.DereferenceStreamDict(o)
				if err != nil || sd == nil || sd.Dict["Resources"] != nil || (category == "XObject" && !isForm(sd.Dict)) {
					continue // an image, or a shading pattern
				}
				if err := w.doc.DecodeStream(sd); err != nil {
					return nil, err
				}
				for name := range names(sd.Content) {
					grew = grew || !used[name]
					used[name] = true
				}
			}
		}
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

func isForm(d types.Dict) bool {
	s := d.NameEntry("Subtype")
	return s != nil && *s == "Form"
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
