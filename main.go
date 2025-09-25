package main

import "time"

type Bin struct {
	id        string
	private   bool
	createdAt time.Time
	name      string
}

type BinList struct {
	Bins []Bin
}

func newBin(id, name string, private bool) *Bin {
	return &Bin{
		id:        id,
		name:      name,
		private:   private,
		createdAt: time.Now(),
	}
}

func newBinList() *BinList {
	return &BinList{
		Bins: make([]Bin, 0),
	}
}

func main() {

}
