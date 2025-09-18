package twaddr

import (
	_ "embed"
	"encoding/json"
	"regexp"
	"strings"
	"sync"

	"github.com/armon/go-radix"
)

var (
	//go:embed dataset.json
	datasetData []byte

	once          sync.Once
	dataset       Dataset
	defaultParser *Parser

	datasetNormalizer = strings.NewReplacer(
		"台", "臺",
	)
	addressNormalizer = strings.NewReplacer(
		"１", "1",
		"２", "2",
		"３", "3",
		"４", "4",
		"５", "5",
		"６", "6",
		"７", "7",
		"８", "8",
		"９", "9",
		"０", "0",
		"一", "1",
		"二", "2",
		"三", "3",
		"四", "4",
		"五", "5",
		"六", "6",
		"七", "7",
		"八", "8",
		"九", "9",
	)
)

type Dataset struct {
	Cities      []string            `json:"cities"`
	Districts   map[string][]string `json:"districts"`
	AreaTrie    map[string]string   `json:"areaTrie"`
	VillageTrie map[string]string   `json:"villageTrie"`
	RoadTrie    map[string]string   `json:"roadTrie"`
}

func init() {
	once.Do(func() {
		if err := json.Unmarshal(datasetData, &dataset); err != nil {
			panic(err)
		}
	})
}

func Cities() []string {
	return dataset.Cities
}

func Districts(city string) []string {
	return dataset.Districts[city]
}

type Parser struct {
	area    *radix.Tree
	village *radix.Tree
	road    *radix.Tree
}

func NewParser() (*Parser, error) {
	area := radix.New()
	village := radix.New()
	road := radix.New()
	for k, v := range dataset.AreaTrie {
		area.Insert(k, v)
	}
	for k, v := range dataset.VillageTrie {
		village.Insert(k, v)
	}
	for k, v := range dataset.RoadTrie {
		road.Insert(k, v)
	}
	return &Parser{
		area:    area,
		village: village,
		road:    road,
	}, nil
}

type Info struct {
	Area    string
	Village string
	Road    string
	Lane    string // 巷
	Alley   string // 弄
	Number  string // 號
	Floor   string // 樓
	Room    string // 室
}

func (info *Info) String() string {
	var parts []string
	if info.Room != "" {
		parts = append(parts, "Rm. "+info.Room)
	}
	if info.Floor != "" {
		if strings.Contains(info.Floor, "-") {
			floorParts := strings.Split(info.Floor, "-")
			if len(floorParts) == 2 {
				parts = append(parts, floorParts[0]+" F.-"+floorParts[1])
			} else {
				parts = append(parts, info.Floor+" F.")
			}
		} else if strings.HasPrefix(info.Floor, "B") {
			// Basement floor (B1, B2, etc.)
			parts = append(parts, info.Floor+".")
		} else {
			parts = append(parts, info.Floor+" F.")
		}
	}
	if info.Number != "" {
		parts = append(parts, "No. "+info.Number)
	}
	if info.Alley != "" {
		parts = append(parts, "Aly. "+info.Alley)
	}
	if info.Lane != "" {
		parts = append(parts, "Ln. "+info.Lane)
	}
	if info.Road != "" {
		parts = append(parts, info.Road)
	}
	if info.Village != "" {
		parts = append(parts, info.Village)
	}
	if info.Area != "" {
		parts = append(parts, info.Area)
		parts = append(parts, "Taiwan (R.O.C.)")
	}
	return strings.Join(parts, ", ")
}

func (p *Parser) longestMatch(trie *radix.Tree, src string) (string, string) {
	matchedStr, v, matched := trie.LongestPrefix(datasetNormalizer.Replace(src))
	if !matched {
		return src, ""
	}
	return src[len(matchedStr):], v.(string)
}

func (p *Parser) Parse(addr string) string {
	var (
		remain string
		info   Info
	)
	remain, info.Area = p.longestMatch(p.area, addr)
	remain, info.Village = p.longestMatch(p.village, remain)
	remain, info.Road = p.longestMatch(p.road, remain)
	p.parseAddress(remain, &info)
	return info.String()
}

func (p *Parser) parseAddress(s string, info *Info) {
	remain := addressNormalizer.Replace(s)
	remain = p.parseLane(remain, info)
	remain = p.parseAlley(remain, info)
	remain = p.parseNumber(remain, info)
	remain = p.parseFloor(remain, info)
	remain = p.parseRoom(remain, info)
}

type Pattern struct {
	Regex   *regexp.Regexp
	Extract func([]string) string
}

type Patterns []Pattern

func (patterns Patterns) ExtractFirstMatch(s string) (string, string) {
	for _, pattern := range patterns {
		if match := pattern.Regex.FindStringSubmatch(s); len(match) > 1 {
			return pattern.Extract(match), pattern.Regex.ReplaceAllString(s, "")
		}
	}
	return "", s
}

func (p *Parser) parseLane(s string, info *Info) string {
	patterns := Patterns{
		{regexp.MustCompile(`([\d\-]+)巷`), func(m []string) string { return m[1] }},
	}
	info.Lane, s = patterns.ExtractFirstMatch(s)
	return s
}

func (p *Parser) parseAlley(s string, info *Info) string {
	patterns := Patterns{
		{regexp.MustCompile(`([\d\-]+)弄`), func(m []string) string { return m[1] }},
	}
	info.Alley, s = patterns.ExtractFirstMatch(s)
	return s
}

func (p *Parser) parseNumber(s string, info *Info) string {
	patterns := Patterns{
		{regexp.MustCompile(`(\d+)號之(\d+)`), func(m []string) string { return m[1] + "-" + m[2] }},
		{regexp.MustCompile(`(\d+)-(\d+)號`), func(m []string) string { return m[1] + "-" + m[2] }},
		{regexp.MustCompile(`(\d+)號`), func(m []string) string { return m[1] }},
	}
	info.Number, s = patterns.ExtractFirstMatch(s)
	return s
}

func (p *Parser) parseFloor(s string, info *Info) string {
	patterns := Patterns{
		{regexp.MustCompile(`地下([\d]+)樓`), func(m []string) string { return "B" + m[1] }},
		{regexp.MustCompile(`(\d+)樓之(\d+)`), func(m []string) string { return m[1] + "-" + m[2] }},
		{regexp.MustCompile(`(\d+)樓`), func(m []string) string { return m[1] }},
		{regexp.MustCompile(`([A-Z]\d+)$`), func(m []string) string { return m[1] }},
	}
	info.Floor, s = patterns.ExtractFirstMatch(s)
	return s
}

func (p *Parser) parseRoom(s string, info *Info) string {
	patterns := Patterns{
		{regexp.MustCompile(`([A-Za-z\d]+)室`), func(m []string) string { return m[1] }},
	}
	info.Room, s = patterns.ExtractFirstMatch(s)
	return s
}
