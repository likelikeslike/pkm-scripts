package generator

import (
	"strings"

	"golang.org/x/net/html"
)

var normalizedGames = buildNormalizedGames()

type SpriteInfo struct {
	Form string
	URL  string
}

func extractSpritesFromTable(n *html.Node, name string) []Sprite {
	var sprites []Sprite

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "table" && hasClass(n, "sprites-table") {
			var thead, tbody *html.Node
			for c := n.FirstChild; c != nil; c = c.NextSibling {
				if c.Type == html.ElementNode && c.Data == "thead" {
					thead = c
				} else if c.Type == html.ElementNode && c.Data == "tbody" {
					tbody = c
				}
			}
			if thead != nil && tbody != nil {
				sprites = append(sprites, spritesFromTableParts(thead, tbody, name)...)
			}
		}

		for c := n.FirstChild; c != nil; c = c.NextSibling {
			traverse(c)
		}
	}
	traverse(n)

	return sprites
}

func spritesFromTableParts(thead, tbody *html.Node, name string) []Sprite {
	cols := spriteTableColumns(thead)
	var sprites []Sprite

	for tr := tbody.FirstChild; tr != nil; tr = tr.NextSibling {
		if tr.Type != html.ElementNode || tr.Data != "tr" {
			continue
		}

		gameName, spriteInfo := spriteTableRow(tr)
		if game, ok := normalizedGames[normalizeGameName(gameName)]; ok {
			sprites = append(sprites, spritesForGame(name, game, cols, spriteInfo)...)
		}
	}

	return sprites
}

func buildNormalizedGames() map[string]string {
	games := make(map[string]string, len(Games))
	for _, game := range Games {
		games[normalizeGameName(game)] = game
	}
	return games
}

func normalizeGameName(game string) string {
	return strings.ToLower(strings.ReplaceAll(game, " ", ""))
}

func spriteTableColumns(thead *html.Node) []string {
	var cols []string
	for c := thead.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "tr" {
			for th := c.FirstChild; th != nil; th = th.NextSibling {
				if th.Type == html.ElementNode && th.Data == "th" {
					if th.FirstChild != nil && th.FirstChild.Type == html.TextNode {
						cols = append(cols, strings.TrimSpace(th.FirstChild.Data))
					}
				}
			}
		}
	}
	return cols
}

func spriteTableRow(tr *html.Node) (string, [][]SpriteInfo) {
	var gameName string
	var spriteInfo [][]SpriteInfo

	for td := tr.FirstChild; td != nil; td = td.NextSibling {
		if td.Type != html.ElementNode || td.Data != "td" {
			continue
		}
		if hasClass(td, "cell-sprite-games") {
			gameName = spriteGameName(td)
		} else if hasClass(td, "cell-sprite-list") {
			spriteInfo = append(spriteInfo, spriteInfoList(td))
		} else if td.FirstChild != nil && td.FirstChild.Type == html.TextNode && strings.TrimSpace(td.FirstChild.Data) == "—" {
			spriteInfo = append(spriteInfo, []SpriteInfo{})
		}
	}

	return gameName, spriteInfo
}

func spriteGameName(td *html.Node) string {
	gameName := ""
	if td.FirstChild != nil && td.FirstChild.Type == html.TextNode {
		gameName = strings.TrimSpace(td.FirstChild.Data)
	}
	for br := td.FirstChild; br != nil; br = br.NextSibling {
		if br.Type == html.ElementNode && br.Data == "br" {
			if br.NextSibling != nil && br.NextSibling.Type == html.TextNode {
				gameName += strings.TrimSpace(br.NextSibling.Data)
			}
		}
	}
	return gameName
}

func spriteInfoList(td *html.Node) []SpriteInfo {
	var info []SpriteInfo
	for c := td.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.ElementNode && c.Data == "span" && hasClass(c, "sprites-table-card") {
			if sprite, ok := spriteInfoFromCard(c); ok {
				info = append(info, sprite)
			}
		}
	}
	return info
}

func spriteInfoFromCard(card *html.Node) (SpriteInfo, bool) {
	form := ""
	imageURL := ""
	for n := card.FirstChild; n != nil; n = n.NextSibling {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, attr := range n.Attr {
				if attr.Key == "href" {
					imageURL = strings.TrimSpace(attr.Val)
				}
			}
		} else if n.Type == html.ElementNode && n.Data == "small" && hasClass(n, "text-muted") {
			if n.FirstChild != nil && n.FirstChild.Type == html.TextNode {
				form = strings.TrimSpace(n.FirstChild.Data)
			}
		}
	}
	if imageURL == "" {
		return SpriteInfo{}, false
	}
	return SpriteInfo{Form: form, URL: imageURL}, true
}

func spritesForGame(name, game string, cols []string, spriteInfo [][]SpriteInfo) []Sprite {
	var sprites []Sprite
	for i, infos := range spriteInfo {
		if i >= len(cols) {
			continue
		}
		labelStr := cols[i]
		shiny := strings.Contains(labelStr, "Shiny")
		labels := strings.Split(labelStr, ", ")
		for _, info := range infos {
			sprites = append(sprites, Sprite{
				PokemonName: name,
				Game:        game,
				Form:        info.Form,
				Labels:      labels,
				Shiny:       shiny,
				ImageURL:    info.URL,
			})
		}
	}
	return sprites
}
