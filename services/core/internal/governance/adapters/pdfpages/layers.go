package pdfpages

// Optional content: without the catalogue's OCProperties a layer that was off would show in the new file, an old sum
// over a new one.

import (
	"context"

	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/model"
	"github.com/pdfcpu/pdfcpu/pkg/pdfcpu/types"
)

// carried is the page entry that takes the layers through ExtractPages, which renumbers objects: in a page they are
// renumbered together with the content that refers to them.
const carried = "SpilnoLayers"

// carryLayers puts what says which layers show on the first kept page. A layer keeps no name: it may quote another page.
func (w walk) carryLayers(ctx context.Context, first int) error {
	catalog, err := w.doc.Catalog()
	if err != nil {
		return err
	}
	all, err := w.doc.DereferenceDict(catalog["OCProperties"])
	if err != nil || all == nil {
		return err
	}
	layers, err := w.doc.DereferenceArray(all["OCGs"])
	if err != nil {
		return err
	}
	for _, o := range layers {
		layer, err := w.doc.DereferenceDict(o)
		if err != nil {
			return err
		}
		if layer == nil {
			continue
		}
		keep(layer, []string{"Type", "Intent", "Usage"})
		layer["Name"] = types.StringLiteral("layer")
	}
	shown, err := w.doc.DereferenceDict(all["D"])
	if err != nil {
		return err
	}
	if shown == nil {
		shown = types.Dict{}
	}
	keep(shown, []string{"BaseState", "ON", "OFF", "AS", "Intent"})
	page, _, _, err := w.doc.PageDict(ctx, first, false)
	if err != nil {
		return err
	}
	page[carried] = types.Dict{"OCGs": layers, "D": shown}
	return nil
}

// restoreLayers moves them from the first page of the new file to its catalogue.
func restoreLayers(ctx context.Context, part *model.Context) error {
	// The new context has not counted its pages yet.
	if err := part.EnsurePageCount(); err != nil {
		return err
	}
	page, _, _, err := part.PageDict(ctx, 1, false)
	if err != nil {
		return err
	}
	layers, ok := page[carried]
	if !ok {
		return nil
	}
	page.Delete(carried)
	catalog, err := part.Catalog()
	if err != nil {
		return err
	}
	catalog["OCProperties"] = layers
	// For a trim the writer deletes OCProperties from the catalogue.
	part.Cmd = model.OPTIMIZE
	return nil
}
