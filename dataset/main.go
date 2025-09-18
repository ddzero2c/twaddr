package main

import (
	"bytes"
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log/slog"
	"os"
	"strconv"
	"strings"
)

var replacer = strings.NewReplacer(
	"’", "'",
)

func main() {
	if err := run(); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}

func run() error {
	m := map[string]any{}
	hierarchy, err := processArea()
	if err != nil {
		return fmt.Errorf("processing county data: %w", err)
	}
	cities := []string{}
	districts := map[string][]string{}
	areaTrieData := map[string]string{}
	for _, city := range hierarchy {
		cities = append(cities, city.Name)
		areaTrieData[city.Name] = city.EnglishName
		for _, district := range city.Districts {
			districts[city.Name] = append(districts[city.Name], district.Name)
			en := district.EnglishName + ", " + city.EnglishName + " " + strconv.Itoa(district.PostalCode)
			areaTrieData[district.Name] = en
			areaTrieData[city.Name+district.Name] = en
		}
	}
	villageTrieData, err := processVillage()
	if err != nil {
		return fmt.Errorf("processing village data: %w", err)
	}
	roadTrieData, err := processRoad()
	if err != nil {
		return fmt.Errorf("processing road data: %w", err)
	}
	m["cities"] = cities
	m["districts"] = districts
	m["areaTrie"] = areaTrieData
	m["villageTrie"] = villageTrieData
	m["roadTrie"] = roadTrieData
	f, err := os.OpenFile("dataset.json", os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return fmt.Errorf("opening JSON files: %w", err)
	}
	defer f.Close()
	if err := json.NewEncoder(f).Encode(m); err != nil {
		return fmt.Errorf("encoding mapping: %w", err)
	}
	return nil
}

//go:embed road.txt
var roadData []byte

func processRoad() (map[string]string, error) {
	m := map[string]string{}
	r := csv.NewReader(bytes.NewReader(roadData))
	for {
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading road CSV file: %w", err)
		}
		m[record[0]] = replacer.Replace(strings.Trim(record[1], "\""))
	}
	return m, nil
}

//go:embed village.txt
var villageData []byte

func processVillage() (map[string]string, error) {
	m := map[string]string{}
	r := csv.NewReader(bytes.NewReader(villageData))
	for {
		data, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("reading village CSV file: %w", err)
		}
		record := strings.Split(data[0], ",")
		m[record[0]] = replacer.Replace(strings.Trim(record[1], "\""))
	}
	return m, nil
}

//go:embed County_h_10906.xml
var countyData []byte

type CountyData struct {
	Records []CountyRecord `xml:"County_h_10906"`
}

type CountyRecord struct {
	PostalCode   string `xml:"欄位1"`
	CityDistrict string `xml:"欄位2"`
	EnglishName  string `xml:"欄位3"`
}

type City struct {
	Name        string     `json:"name"`
	EnglishName string     `json:"english"`
	Districts   []District `json:"districts"`
	Order       int        `json:"-"`
}

type District struct {
	Name        string `json:"name"`
	EnglishName string `json:"english"`
	PostalCode  int    `json:"postal_code"`
}

func processArea() ([]*City, error) {
	var data CountyData
	if err := xml.NewDecoder(bytes.NewReader(countyData)).Decode(&data); err != nil {
		return nil, fmt.Errorf("decoding county XML file: %w", err)
	}
	dup := map[string]*City{}
	count := 0
	for _, record := range data.Records {
		cityName := string([]rune(record.CityDistrict)[:3])
		districtName := string([]rune(record.CityDistrict)[3:])
		enNames := strings.Split(record.EnglishName, ",")
		if len(enNames) != 2 {
			slog.Warn("invalid English name", "name", record.EnglishName)
			continue
		}
		cityEnName := replacer.Replace(strings.TrimSpace(enNames[1]))
		districtEnName := replacer.Replace(strings.TrimSpace(enNames[0]))
		if _, ok := dup[cityName]; !ok {
			dup[cityName] = &City{
				Name:        cityName,
				EnglishName: cityEnName,
				Order:       count,
			}
			count++
		}
		postalCode, err := strconv.Atoi(record.PostalCode)
		if err != nil {
			return nil, fmt.Errorf("parsing postal code: %w", err)
		}
		dup[cityName].Districts = append(dup[cityName].Districts, District{
			Name:        districtName,
			EnglishName: districtEnName,
			PostalCode:  postalCode,
		})
	}
	citydistrict := make([]*City, len(dup))
	for _, v := range dup {
		citydistrict[v.Order] = v
	}
	return citydistrict, nil
}
