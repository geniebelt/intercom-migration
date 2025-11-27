package intercom

func (c *Client) ListTags() ([]Tag, error) {
	var result TagList
	err := c.Get("/tags", nil, &result)
	if err != nil {
		return nil, err
	}
	return result.Tags, nil
}

func (c *Client) CreateTag(name string) (*Tag, error) {
	req := CreateTagRequest{Name: name}
	var tag Tag
	err := c.Post("/tags", req, &tag)
	if err != nil {
		return nil, err
	}
	return &tag, nil
}
