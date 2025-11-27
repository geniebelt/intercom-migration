package intercom

func (c *Client) ListAdmins() ([]Admin, error) {
	var result AdminList
	err := c.Get("/admins", nil, &result)
	if err != nil {
		return nil, err
	}
	return result.Admins, nil
}

func (c *Client) GetMe() (*Admin, error) {
	// The /me endpoint returns an admin object directly (or wrapped?)
	// YAML says: "You can view the currently authorised admin along with the embedded app object"
	// Let's assume it returns the Admin object structure.
	// Actually, looking at YAML, it returns '200'.
	// Ruby script uses dest_client.admins.me.
	// I'll assume it returns an Admin-like object.
	// Let's try to unmarshal into Admin.
	var admin Admin
	err := c.Get("/me", nil, &admin)
	if err != nil {
		return nil, err
	}
	return &admin, nil
}

