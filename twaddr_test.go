package twaddr

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func Test_twaddr_parse(t *testing.T) {
	testcases := []struct {
		input string
		want  string
	}{
		// Basic address formats
		{"高雄市前金區中正四路211號", "No. 211, Zhongzheng 4th Rd., Qianjin Dist., Kaohsiung City 801, Taiwan (R.O.C.)"},
		{"臺北市大安區嘉興街323巷3號7樓", "7 F., No. 3, Ln. 323, Jiaxing St., Da'an Dist., Taipei City 106, Taiwan (R.O.C.)"},
		{"台北市大安區信義路四段30巷12號", "No. 12, Ln. 30, Sec. 4, Xinyi Rd., Da'an Dist., Taipei City 106, Taiwan (R.O.C.)"},
		{"新竹市東區光復路二段101巷25弄11號", "No. 11, Aly. 25, Ln. 101, Sec. 2, Guangfu Rd., East Dist., Hsinchu City 300, Taiwan (R.O.C.)"},
		{"台南市東區大學路1巷3弄5號", "No. 5, Aly. 3, Ln. 1, Daxue Rd., East Dist., Tainan City 701, Taiwan (R.O.C.)"},
		{"彰化縣員林市三愛里中山路123號", "No. 123, Zhongshan Rd., San'ai Vil., Yuanlin City, Changhua County 510, Taiwan (R.O.C.)"},
		{"南投縣埔里鎮房里里中山路四段1號", "No. 1, Sec. 4, Zhongshan Rd., Fangli Vil., Puli Township, Nantou County 545, Taiwan (R.O.C.)"},
		{"屏東縣內埔鄉豐田村建國路230號", "No. 230, Jianguo Rd., Fengtian Vil., Neipu Township, Pingtung County 912, Taiwan (R.O.C.)"},

		// Room and Floor
		{"台北市中正區八德路一段1巷2弄3號之1 5樓之4 A室", "Rm. A, 5 F.-4, No. 3-1, Aly. 2, Ln. 1, Sec. 1, Bade Rd., Zhongzheng Dist., Taipei City 100, Taiwan (R.O.C.)"},
		{"台北市松山區民生東路三段130號3樓", "3 F., No. 130, Sec. 3, Minsheng E. Rd., Songshan Dist., Taipei City 105, Taiwan (R.O.C.)"},
		{"高雄市苓雅區四維三路2號12樓A室", "Rm. A, 12 F., No. 2, Siwei 3rd Rd., Lingya Dist., Kaohsiung City 802, Taiwan (R.O.C.)"},
		{"台中市北區進化北路238號4樓之1", "4 F.-1, No. 238, Jinhua N. Rd., North Dist., Taichung City 404, Taiwan (R.O.C.)"},
		{"台北市中正區八德路一段1巷2弄3號4樓之5A室", "Rm. A, 4 F.-5, No. 3, Aly. 2, Ln. 1, Sec. 1, Bade Rd., Zhongzheng Dist., Taipei City 100, Taiwan (R.O.C.)"},
		{"新北市板橋區文化路188巷44弄11號3樓B室", "Rm. B, 3 F., No. 11, Aly. 44, Ln. 188, Wenhua Rd., Banqiao Dist., New Taipei City 220, Taiwan (R.O.C.)"},
		{"台中市西屯區至善路234巷15弄27號", "No. 27, Aly. 15, Ln. 234, Zhishan Rd., Xitun Dist., Taichung City 407, Taiwan (R.O.C.)"},
		{"台北市信義區基隆路一段200號B1", "B1., No. 200, Sec. 1, Keelung Rd., Xinyi Dist., Taipei City 110, Taiwan (R.O.C.)"},
		{"台中市西區台灣大道二段2號地下一樓", "B1., No. 2, Sec. 2, Taiwan Blvd., West Dist., Taichung City 403, Taiwan (R.O.C.)"},
		{"台北市大安區復興南路一段390號B2室", "Rm. B2, No. 390, Sec. 1, Fuxing S. Rd., Da'an Dist., Taipei City 106, Taiwan (R.O.C.)"},

		// 之
		{"台北市中正區羅斯福路一段4號之1", "No. 4-1, Sec. 1, Roosevelt Rd., Zhongzheng Dist., Taipei City 100, Taiwan (R.O.C.)"},
		{"新北市永和區中山路一段238號之3", "No. 238-3, Sec. 1, Zhongshan Rd., Yonghe Dist., New Taipei City 234, Taiwan (R.O.C.)"},
		{"台中市南屯區文心路一段186號之2", "No. 186-2, Sec. 1, Wenxin Rd., Nantun Dist., Taichung City 408, Taiwan (R.O.C.)"},
		{"台北市信義區基隆路一段200號3樓之1", "3 F.-1, No. 200, Sec. 1, Keelung Rd., Xinyi Dist., Taipei City 110, Taiwan (R.O.C.)"},
		{"台中市西區台灣大道二段2號15樓之4", "15 F.-4, No. 2, Sec. 2, Taiwan Blvd., West Dist., Taichung City 403, Taiwan (R.O.C.)"},
		{"高雄市前金區中正四路211號2樓之2", "2 F.-2, No. 211, Zhongzheng 4th Rd., Qianjin Dist., Kaohsiung City 801, Taiwan (R.O.C.)"},

		// Chinese numbers
		{"台北市大安區信義路四段一號", "No. 1, Sec. 4, Xinyi Rd., Da'an Dist., Taipei City 106, Taiwan (R.O.C.)"},
		{"台北市大安區信義路四段１號２樓", "2 F., No. 1, Sec. 4, Xinyi Rd., Da'an Dist., Taipei City 106, Taiwan (R.O.C.)"},

		// Dash
		{"台北市中正區南海路3-1號", "No. 3-1, Nanhai Rd., Zhongzheng Dist., Taipei City 100, Taiwan (R.O.C.)"},
		{"新北市新店區北新路一段297-1號", "No. 297-1, Sec. 1, Beixin Rd., Xindian Dist., New Taipei City 231, Taiwan (R.O.C.)"},
		{"台中市西區台灣大道二段2-6號", "No. 2-6, Sec. 2, Taiwan Blvd., West Dist., Taichung City 403, Taiwan (R.O.C.)"},
	}
	parser, err := NewParser()
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range testcases {
		t.Run(tc.input, func(t *testing.T) {
			got := parser.Parse(tc.input)
			require.Equal(t, tc.want, got)
		})
	}
}
