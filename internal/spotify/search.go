package spotify

import (
	"fmt"
	"net/url"
)

func (c *Client) Search(query, types string, limit int) (*SearchResults, error) {
	endpoint := fmt.Sprintf("/search?q=%s&type=%s&limit=%d",
		url.QueryEscape(query), types, limit)
	var r SearchResults
	return &r, c.get(endpoint, &r)
}
