package news

type Game struct {
	AppID int    `json:"appid"`
	Name  string `json:"name"`
}

type Item struct {
	Gid   string `json:"gid"`
	Title string `json:"title"`
	URL   string `json:"url"`
	Date  int64  `json:"date"`
	//Content string `json:"contents"`
}
