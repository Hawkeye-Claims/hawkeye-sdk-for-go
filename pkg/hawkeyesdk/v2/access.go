package hawkeye

import "strings"

func (c *Client) isAdmin() bool {
	return strings.HasSuffix(c.baseURL, "/admin")
}
