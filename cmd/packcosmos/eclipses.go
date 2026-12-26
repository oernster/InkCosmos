package main

import (
	"context"
	"fmt"
	"net/http"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/wikipedia"

	"inkcosmos/internal/application"
	"inkcosmos/internal/infrastructure/packed"
	"inkcosmos/internal/infrastructure/sources"
)

// The pages of NASA's tables of eclipses: those of a century have the figures
// and those of ten years the parts of the world.
const (
	centuryTables = "https://eclipse.gsfc.nasa.gov/%sEcat5/%sE%s.html"
	decadeTables  = "https://eclipse.gsfc.nasa.gov/%sEdecade/%sEdecade%d.html"
	firstDecade   = 1901
	lastDecade    = 2091
	decade        = 10
)

var centuries = []string{"1901-2000", "2001-2100"}

// eclipseTables makes the eclipses.
func eclipseTables(ctx context.Context, from string, client *http.Client) error {
	tables := sources.EclipseTables()
	for i := range tables {
		read := &tables[i]
		page := func(name, address string, into *[][]byte) error {
			raw, err := checked(ctx, pinned.Source{Name: name, Address: address, Sum: eclipseSums[name]}, from)
			*into = append(*into, raw)
			return err
		}
		for _, c := range centuries {
			if err := page(read.Letter+"E"+c+".html", fmt.Sprintf(centuryTables, read.Letter, read.Letter, c), &read.Centuries); err != nil {
				return err
			}
		}
		for year := firstDecade; year <= lastDecade; year += decade {
			if err := page(fmt.Sprintf("%sEdecade%d.html", read.Letter, year), fmt.Sprintf(decadeTables, read.Letter, read.Letter, year), &read.Decades); err != nil {
				return err
			}
		}
	}
	all, err := sources.ReadEclipses(tables...)
	if err != nil {
		return err
	}
	told, err := sources.TellEclipses(ctx, client, wikipedia.API, all, application.ArticleOn)
	if err != nil {
		return err
	}
	fmt.Println(len(all), "eclipses,", told, "with an article")
	raw, err := packed.EncodeEclipses(all)
	if err != nil {
		return err
	}
	return write(packed.EclipsesFile, raw)
}

// eclipseSums are the pages' SHA-256.
var eclipseSums = map[string]string{
	"LE1901-2000.html":  "972e37819ec3f8e8b3f48fd38a06984636f6733812a1fa2557e25600d2204532",
	"LE2001-2100.html":  "0f640913669a640418f05c173cea0bdeca194fcac6b5b196b6b9ab1b08122792",
	"LEdecade1901.html": "ae3479295c71dca4db6ebbf39ea1317c20758a95b4f339b07f121272bb94b703",
	"LEdecade1911.html": "a17bf125866014252bc381c140ab974ef49b58466af0be541212dcecb28632e4",
	"LEdecade1921.html": "db2f895c8524dde65d007d8733bbc3976d69cb7842213ef75d576a5eb237f992",
	"LEdecade1931.html": "1774cb494752f1a08fd16a2fcceb9245552f5a4eb4e225b0a10c6329e38e980e",
	"LEdecade1941.html": "2a7156fc4681a87f8899b5ed801da1a5779a74ebe329b2c005db0bfc6b302428",
	"LEdecade1951.html": "c2b405d78bd7a55ceb58a0724f2baf8487a45587ba56590b6a702a8c8dfbe425",
	"LEdecade1961.html": "be46a72834824eea7328a3426b651e073e35ab4a670f9ce443d11c854e8898b5",
	"LEdecade1971.html": "bb03a6c31a9510f8d2f2a02de1a2722db568d32c3699ad0314e4328129489758",
	"LEdecade1981.html": "955b0f2648ae70faf9a58372cd026c67db7db3c0028a21200fb4e7662221094a",
	"LEdecade1991.html": "d07f56f52651326fd65e62a92c2d2ce4b19a44f3e3d003187e4b4335ee644955",
	"LEdecade2001.html": "2eb259a2c97ae45a1f49e7f61ea040e918ee8541ea31e3d63a556a9b97390aa0",
	"LEdecade2011.html": "614c0236d575aeb6b28a64993072238fc615477f88f4816458cfd17058732b5c",
	"LEdecade2021.html": "0ff99e5fed9853e7669c44cc2ee9754d9ab55c4ea203321b278b64fdaad4005d",
	"LEdecade2031.html": "247ea295f6ba56e8c6f2c88f708d8ba438bc9c8974fe0493c97b5af77c77de79",
	"LEdecade2041.html": "9a0b4a70c5743c781392cd8d204afddaa8e99f05474aab4b17b07fa770e04d7d",
	"LEdecade2051.html": "c0397024724f5b61feb855c2af2b7e2774f202514368f634a91f69793f2d6eb9",
	"LEdecade2061.html": "1c96daa8b6a48747e74628c3ab7ede2dc3d41ac978415719e8d2445fb214bc29",
	"LEdecade2071.html": "8d0e1cc2543befe84efc085ca72ed29a17c14bac86dd40539875ae649ad505bc",
	"LEdecade2081.html": "b4e8efce97cabe1b69d562c791fc8afeaffaa9eb3d38768e6e5be7f6022c7b41",
	"LEdecade2091.html": "302f95a1688d2632e3165b8e7f14aeac6f2b4181e06a591af969120a39d5bd89",
	"SE1901-2000.html":  "1daf90d8b3f1763a09b45cc0d838150fc09edbef711fe1be80f2e0c0d8f6d5ff",
	"SE2001-2100.html":  "a9c08f5b4b51d5c85ccfa18d8bfccd98ec8a7d93f06e2d40691943b4105acf9e",
	"SEdecade1901.html": "26e749b85e1b57e05b8df9791eba35a76dee2a01fd3553f046a505c0bf51e817",
	"SEdecade1911.html": "3484b38760c02d39fe0d733f095e04661450ef77dd5f9dc62a45051c6d60d0c0",
	"SEdecade1921.html": "2ad6d58779cc8eaebfe596a1a2ad9f38e82e77bfe96e33e81773d1567e0ef659",
	"SEdecade1931.html": "64c5c0469547169ed583cde2cf9577e819eb6ddf4e3201230bec1e98f30ea37b",
	"SEdecade1941.html": "bf1f54f6dd6fbf6500d1be7149e87ad4bf2c96ebab2b3c9852b5d0e3428a48a7",
	"SEdecade1951.html": "ab171f5f2cfb0ad9b4fd8e531e8960bbd8131209801044d06d245a340664840e",
	"SEdecade1961.html": "3b5ee0a090c9e46aacd9d0e1d25b8aa2624d112f4b834497105b33527d502fe7",
	"SEdecade1971.html": "dc829a0cba2c15aaa8801767954d58c5255661faddfbdf824948a0cb415eddd5",
	"SEdecade1981.html": "b28fa9972c0b43bb46274760c99e541b87a7c8903a93f7d97e0f684110f190f1",
	"SEdecade1991.html": "e45c810555d460542a9fffd48ca89a9c89dd21d54545fed45bb896efd14b9dd1",
	"SEdecade2001.html": "76013a5534b089d042b141e2c1809d12183696b57905378e9596e97479f8dd61",
	"SEdecade2011.html": "3c7fc9ae58352d6a3fa7a43d788030a98053ded426d66d1cfaac2c71775d0676",
	"SEdecade2021.html": "088ec4689e1b6c1987833443483b559d2081d484716af79ff862b3cfebdbc79e",
	"SEdecade2031.html": "0c78a5313342482d9c962880f9b498ee3b1a6720e83572095962b94e990861b2",
	"SEdecade2041.html": "e6d79e7344861aa3ba79d6705c599f5ad5ececd946e5f76dd86de86398dd7be8",
	"SEdecade2051.html": "f1ad418ef956a8faaff9bbfc48605956f1ab6b7112e8bf25c65e8ca9913cd223",
	"SEdecade2061.html": "f9bc0ddfa6c964439141f69bb2cba19b879f70eabe209fb89888d9569e8eaefc",
	"SEdecade2071.html": "113c4cf2b13ce3bcd5dd4b8a1534ae59d58c734ec41c084c33e3b078f0a54f90",
	"SEdecade2081.html": "8cfd8e9ab515b693faf8ed7c49d4021c9a8a69506f6b71cd95bc886446a8a6cb",
	"SEdecade2091.html": "7f19da2563761a4012683bcd32b4fcdb570037dec0b4a60ba8267e9b2ec171a9",
}
