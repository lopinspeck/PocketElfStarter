package main

import (
	"encoding/json"
	"errors"
	"net/url"
	"strings"
	"unicode/utf16"
)

// LineCard only contains the draft. Credentials never enter the preview data.
type LineCard struct {
	Kind    string       `json:"kind"`
	Text    string       `json:"text"`
	Kicker  string       `json:"kicker"`
	Title   string       `json:"title"`
	Body    string       `json:"body"`
	Fields  []LineField  `json:"fields"`
	Note    string       `json:"note"`
	Actions []LineAction `json:"actions"`
}
type LineField struct {
	Label string `json:"label"`
	Value string `json:"value"`
}
type LineAction struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}
type lineObject = map[string]any

const linePurple = "#5B42BF"
const lineCourseHome = "https://slide-1229-production.up.railway.app/"
const lineAssetRoot = "https://raw.githubusercontent.com/lopinspeck/PocketElfStarter/main/frontend/src/assets/"
const lineMascot = lineAssetRoot + "sky-engineer.png"
const lineSprout = lineAssetRoot + "orange-sprout.png"

// Keep the course banner inside the bubble, below the editable actions.
func lineCourseBanner() lineObject {
	image := func(url string) lineObject {
		return lineObject{"type": "image", "url": url, "size": "70px", "flex": 0, "aspectMode": "fit", "aspectRatio": "1:1"}
	}
	title := lineText("AI 智慧事務所實戰", "md", "#202959", true)
	subtitle := lineText("台北場　12/29（二）", "xs", "#675872", false)
	title["align"], subtitle["align"] = "center", "center"
	return lineObject{
		"type": "box", "layout": "horizontal", "alignItems": "center", "backgroundColor": "#FCF6ED",
		"paddingAll": "7px", "paddingStart": "9px", "paddingEnd": "9px", "spacing": "4px",
		"action": lineObject{"type": "uri", "label": "AI 智慧事務所實戰", "uri": lineCourseHome},
		"contents": []lineObject{
			image(lineMascot),
			{"type": "box", "layout": "vertical", "spacing": "4px", "contents": []lineObject{title, subtitle}},
			image(lineSprout),
		},
	}
}

func lineLength(s string) int { return len(utf16.Encode([]rune(s))) }

func (c LineCard) message() (json.RawMessage, error) {
	switch c.Kind {
	case "text":
		if strings.TrimSpace(c.Text) == "" || lineLength(c.Text) > 5000 {
			return nil, errors.New("請輸入 1 到 5,000 個字元的訊息。")
		}
		return json.Marshal(lineObject{"type": "text", "text": c.Text})
	case "info":
		return c.flex()
	default:
		return nil, errors.New("請選擇文字卡或資訊卡。")
	}
}

func lineText(s, size, color string, bold bool) lineObject {
	t := lineObject{"type": "text", "text": s, "size": size, "color": color, "wrap": true}
	if bold {
		t["weight"] = "bold"
	}
	return t
}

func (c LineCard) flex() (json.RawMessage, error) {
	kicker, title := strings.TrimSpace(c.Kicker), strings.TrimSpace(c.Title)
	body, note := strings.TrimSpace(c.Body), strings.TrimSpace(c.Note)
	if title == "" || lineLength(title) > 80 || lineLength(kicker) > 60 {
		return nil, errors.New("請填寫標題，最多 80 個字元。標頭小字最多 60 個字元。")
	}
	if lineLength(body) > 1000 || lineLength(note) > 300 {
		return nil, errors.New("重點訊息最多 1,000 個字元，提醒最多 300 個字元。")
	}
	if len(c.Fields) > 6 || len(c.Actions) > 2 {
		return nil, errors.New("資訊卡最多有六項資訊和兩個連結。")
	}
	var heading, items, links []lineObject
	if kicker != "" {
		heading = append(heading, lineText(kicker, "sm", "#EBE6FF", false))
	}
	heading = append(heading, lineText(title, "xl", "#FFFFFF", true))
	bubble := lineObject{
		"type": "bubble", "size": "mega",
		"header": lineObject{"type": "box", "layout": "vertical", "paddingAll": "17px", "spacing": "5px", "backgroundColor": linePurple, "contents": heading},
	}
	if body != "" {
		items = append(items, lineObject{
			"type": "box", "layout": "vertical", "paddingAll": "12px", "cornerRadius": "10px", "backgroundColor": "#F1EEFF",
			"contents": []lineObject{lineText(body, "md", "#422F94", true)},
		})
	}
	for _, f := range c.Fields {
		label, value := strings.TrimSpace(f.Label), strings.TrimSpace(f.Value)
		if label == "" && value == "" {
			continue
		}
		if label == "" || value == "" || lineLength(label) > 12 || lineLength(value) > 150 {
			return nil, errors.New("每項資訊都要填名稱和內容。名稱最多 12 個字元，內容最多 150 個字元。")
		}
		caption := lineObject{"type": "box", "layout": "horizontal", "spacing": "6px", "alignItems": "center", "contents": []lineObject{
			{"type": "box", "layout": "vertical", "width": "8px", "height": "8px", "cornerRadius": "2px", "backgroundColor": "#8166DF", "contents": []lineObject{}},
			lineText(label, "sm", "#615C76", false),
		}}
		items = append(items, lineObject{"type": "box", "layout": "vertical", "spacing": "3px", "contents": []lineObject{
			caption, lineText(value, "md", "#24213D", false),
		}})
	}
	if note != "" {
		items = append(items, lineText(note, "sm", "#534E6A", false))
	}
	if len(items) > 0 {
		bubble["body"] = lineObject{"type": "box", "layout": "vertical", "paddingAll": "18px", "spacing": "13px", "contents": items}
	}
	for _, l := range c.Actions {
		label, link := strings.TrimSpace(l.Label), strings.TrimSpace(l.URL)
		if label == "" && link == "" {
			continue
		}
		u, err := url.Parse(link)
		if label == "" || lineLength(label) > 20 || lineLength(link) > 1000 || err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || strings.ContainsAny(link, " \t\r\n\\") {
			return nil, errors.New("每個連結都需要按鈕文字和完整的 https:// 網址。不要的按鈕可以移除。")
		}
		bg, fg := linePurple, "#FFFFFF"
		if len(links) > 0 {
			bg, fg = fg, bg
		}
		text := lineText(label, "md", fg, true)
		text["align"] = "center"
		links = append(links, lineObject{
			"type": "box", "layout": "vertical", "backgroundColor": bg, "borderColor": linePurple, "borderWidth": "1px",
			"paddingAll": "10px", "cornerRadius": "9px", "contents": []lineObject{text},
			"action": lineObject{"type": "uri", "label": label, "uri": link},
		})
	}
	var footer []lineObject
	if len(links) > 0 {
		footer = append(footer, lineObject{"type": "box", "layout": "vertical", "paddingAll": "12px", "paddingTop": "2px", "spacing": "8px", "contents": links})
	}
	footer = append(footer, lineCourseBanner())
	bubble["footer"] = lineObject{"type": "box", "layout": "vertical", "paddingAll": "0px", "contents": footer}
	msg, err := json.Marshal(lineObject{"type": "flex", "altText": title, "contents": bubble})
	if err == nil && len(msg) > 29000 {
		return nil, errors.New("這張資訊卡太長，請精簡文字。")
	}
	return msg, err
}
