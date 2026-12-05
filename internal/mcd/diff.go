package mcd

import (
	"bytes"
	"encoding/json"
	"sort"
)

// Statuses lists every change status in report order.
var Statuses = []string{"ADDED", "REMOVED", "MOVED", "ENABLED", "DISABLED", "CHANGED", "UNCHANGED"}

// Slot is the parsed content of one file. In directory mode the slot name is
// the standard file name; in file mode it is "".
type Slot struct {
	Name    string
	Defines []Define
}

// Row is one line of the change report.
type Row struct {
	Status string
	Key    Key
	Old    *Define
	New    *Define
	Slot   string // file slot of the new record (old for REMOVED)
	Also   string // MOVED only: a state or value change on the same row
}

// Rec returns the new record, or the old one when there is no new record.
func (r Row) Rec() *Define {
	if r.New != nil {
		return r.New
	}
	return r.Old
}

func pairStatus(old, new *Define, showAll bool) string {
	switch {
	case old.State == "off" && new.State == "on":
		return "ENABLED"
	case old.State == "on" && new.State == "off":
		return "DISABLED"
	case ValuesEqual(old.Value, new.Value):
		return "UNCHANGED"
	case old.State == "on" || showAll:
		return "CHANGED"
	}
	return "UNCHANGED" // a value change on two disabled lines
}

type slotKey struct {
	slot string
	key  Key
}

type entry struct {
	sk slotKey
	d  *Define
}

func flatten(slots []Slot) ([]entry, map[slotKey]*Define) {
	var list []entry
	index := map[slotKey]*Define{}
	for _, s := range slots {
		for i := range s.Defines {
			d := &s.Defines[i]
			sk := slotKey{s.Name, d.Key()}
			list = append(list, entry{sk, d})
			index[sk] = d
		}
	}
	return list, index
}

// Diff pairs the records of two sides by (slot, name, guard). A key that is
// only on each side in different slots is a move. Rows come back sorted by
// file, line, and key.
func Diff(oldSlots, newSlots []Slot, showAll bool) []Row {
	oList, oIndex := flatten(oldSlots)
	nList, nIndex := flatten(newSlots)
	var rows []Row
	var onlyO, onlyN []entry
	for _, e := range oList {
		if nd, ok := nIndex[e.sk]; ok {
			rows = append(rows, Row{Status: pairStatus(e.d, nd, showAll), Key: e.sk.key, Old: e.d, New: nd, Slot: e.sk.slot})
		} else {
			onlyO = append(onlyO, e)
		}
	}
	for _, e := range nList {
		if _, ok := oIndex[e.sk]; !ok {
			onlyN = append(onlyN, e)
		}
	}

	// Pair leftovers with the same key in another file, first come first served.
	candidates := map[Key][]int{}
	for j, e := range onlyN {
		candidates[e.sk.key] = append(candidates[e.sk.key], j)
	}
	usedO := make([]bool, len(onlyO))
	usedN := make([]bool, len(onlyN))
	for i, e := range onlyO {
		c := candidates[e.sk.key]
		if len(c) == 0 {
			continue
		}
		j := c[0]
		candidates[e.sk.key] = c[1:]
		usedO[i], usedN[j] = true, true
		nd := onlyN[j]
		also := pairStatus(e.d, nd.d, showAll)
		if also == "UNCHANGED" {
			also = ""
		}
		rows = append(rows, Row{Status: "MOVED", Key: e.sk.key, Old: e.d, New: nd.d, Slot: nd.sk.slot, Also: also})
	}
	for i, e := range onlyO {
		if !usedO[i] {
			rows = append(rows, Row{Status: "REMOVED", Key: e.sk.key, Old: e.d, Slot: e.sk.slot})
		}
	}
	for j, e := range onlyN {
		if !usedN[j] {
			rows = append(rows, Row{Status: "ADDED", Key: e.sk.key, New: e.d, Slot: e.sk.slot})
		}
	}
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		ra, rb := a.Rec(), b.Rec()
		switch {
		case ra.File != rb.File:
			return ra.File < rb.File
		case ra.Line != rb.Line:
			return ra.Line < rb.Line
		case a.Key.Name != b.Key.Name:
			return a.Key.Name < b.Key.Name
		}
		return a.Key.Guard < b.Key.Guard
	})
	return rows
}

// Counts maps a status to its number of rows. It marshals in Statuses order.
type Counts map[string]int

// Count returns the row count of every status, zero included.
func Count(rows []Row) Counts {
	c := Counts{}
	for _, s := range Statuses {
		c[s] = 0
	}
	for _, r := range rows {
		c[r.Status]++
	}
	return c
}

// MarshalJSON writes the keys in Statuses order, as the original report does.
func (c Counts) MarshalJSON() ([]byte, error) {
	var b bytes.Buffer
	b.WriteByte('{')
	for i, s := range Statuses {
		if i > 0 {
			b.WriteByte(',')
		}
		k, _ := json.Marshal(s)
		v, _ := json.Marshal(c[s])
		b.Write(k)
		b.WriteByte(':')
		b.Write(v)
	}
	b.WriteByte('}')
	return b.Bytes(), nil
}
