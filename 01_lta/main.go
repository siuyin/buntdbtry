package main

import (
	"bytes"
	"encoding/gob"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"strings"

	"github.com/tidwall/buntdb"
)

const (
	delim = ":"
	md    = 1 / 111319.5 // approx 9e-6 deg to 1 m
)

type ltaVal struct {
	Description      string
	Latitude         float64
	Longitude        float64
	RackType         string
	RackCount        int
	ShelterIndicator string
}

func (v ltaVal) String() string {
	return fmt.Sprintf("%s: (%v,%v): %s: %d, %s", v.Description, v.Latitude, v.Longitude, v.RackType, v.RackCount, v.ShelterIndicator)
}

type lta struct {
	Metadata string   `json:"odata.metadata"`
	Values   []ltaVal `json:"value"`
}

func main() {
	db, err := buntdb.Open("lta.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	//load(db)
	//nearest(db, "[103.773471806293 1.34612636607464]", 500*md) // 1m is approx. 9e-6 degree at the equator
	//nearest(db, "[103.8515133 1.2797774]", 500*md) // central blvd
	nearest(db, "[103.9534205 1.3431473]", 500*md) // simei mrt
	//fmt.Printf("%s\n", dat("/home/siuyin/Documents/omap.json"))
	//set(db, "mykey", "myval")
	//set(db, "mykey/a", "val/a")
	//k := dflt.EnvString("KEY", "mykey/a")
	//fmt.Printf("%s: %v\n", k, get(db, k))
	//list(db)
	fmt.Println(length(db))
}

func parseLTA(path string) *lta {
	var d lta
	if err := json.Unmarshal(dat(path), &d); err != nil {
		log.Fatal("parseLTA: ", err)
	}

	return &d
}

func dat(path string) []byte {
	d, err := os.ReadFile(path)
	if err != nil {
		log.Fatal("dat: ", err)
	}
	return d
}
func set(db *buntdb.DB, k, v string) {
	if err := db.Update(func(tx *buntdb.Tx) error {
		_, _, err := tx.Set(k, v, nil)
		return err
	}); err != nil {
		log.Println(err)
	}
}

func get(db *buntdb.DB, k string) string {
	var (
		val string
		err error
	)

	db.View(func(tx *buntdb.Tx) error {
		val, err = tx.Get(k)
		return err
	})
	if err != nil {
		log.Printf("%s: %v\n", k, err)
		return ""
	}

	return val
}

func list(db *buntdb.DB) {
	if err := db.View(func(tx *buntdb.Tx) error {
		return tx.Ascend("", func(k, v string) bool {
			fmt.Println(k)
			return true
		})
	}); err != nil {
		log.Println(err)
	}
}

func nearest(db *buntdb.DB, p string, r float64) {
	db.CreateSpatialIndex("racks", "*:pos", buntdb.IndexRect)
	db.View(func(tx *buntdb.Tx) error {
		tx.Nearby("racks", p, func(key, val string, dist float64) bool {
			if math.Sqrt(dist) > r {
				return false
			}

			k := strings.Split(key, delim)[0]
			buf := bytes.NewBufferString(get(db, k))
			dec := gob.NewDecoder(buf)
			var lv ltaVal
			if err := dec.Decode(&lv); err != nil {
				log.Fatal("dec: ", err)
			}

			fmt.Printf("%s: %s: %.3vm\n", k, lv, math.Sqrt(dist)/md)
			return true
		})

		return nil
	})
}

func load(db *buntdb.DB) {
	loadDoc(db, "/home/siuyin/Documents/ltaeast.json")
	loadDoc(db, "/home/siuyin/Documents/ltawest.json")
	loadDoc(db, "/home/siuyin/Documents/ltanorth.json")
	loadDoc(db, "/home/siuyin/Documents/ltanortheast.json")
	db.Shrink()
}
func loadDoc(db *buntdb.DB, path string) {
	l := parseLTA(path)
	db.CreateSpatialIndex("racks", "*"+delim+"pos", buntdb.IndexRect)
	for i, r := range l.Values {
		var buf bytes.Buffer
		fmt.Println(i, r)
		enc := gob.NewEncoder(&buf)
		if err := enc.Encode(r); err != nil {
			log.Fatal("encode: ", err)
		}
		k := fmt.Sprintf("%s(%v,%v)", r.Description, r.Latitude, r.Longitude)
		set(db, k, (&buf).String())
		set(db, k+delim+"pos", fmt.Sprintf("[%v %v]", r.Longitude, r.Latitude))
	}
}
func length(db *buntdb.DB) int {
	n := 0
	db.View(func(tx *buntdb.Tx) error {
		var err error
		n, err = tx.Len()
		return err
	})
	return n
}
