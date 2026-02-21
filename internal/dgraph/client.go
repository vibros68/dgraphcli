package dgraph

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client struct {
	alphaEndpoint string
	httpClient    *http.Client
}

func NewClient(alphaEndpoint string) *Client {
	return &Client{
		alphaEndpoint: alphaEndpoint,
		httpClient:    &http.Client{},
	}
}

// graphqlRequest sends a GraphQL request to the Dgraph admin endpoint.
// accessJWT and namespaceID are optional; pass empty string / 0 to skip.
func (c *Client) graphqlRequest(query string, variables map[string]any, accessJWT string, namespaceID int64) ([]byte, error) {
	body, err := json.Marshal(map[string]any{
		"query":     query,
		"variables": variables,
	})
	if err != nil {
		return nil, err
	}

	req, err := http.NewRequest(http.MethodPost, c.alphaEndpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if accessJWT != "" {
		req.Header.Set("X-Dgraph-AccessToken", accessJWT)
	}
	if namespaceID > 0 {
		req.Header.Set("X-Dgraph-Namespace", fmt.Sprintf("%d", namespaceID))
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

// Login authenticates as the guardian user in the default namespace and returns an access JWT.
func (c *Client) Login(user, password string) (string, error) {
	return c.LoginToNamespace(user, password, 0)
}

// LoginToNamespace authenticates as the guardian user in the given namespace and returns an access JWT.
// Use namespaceID = 0 for the default namespace.
func (c *Client) LoginToNamespace(user, password string, namespaceID int64) (string, error) {
	const query = `
mutation Login($user: String!, $pass: String!, $namespace: Int) {
  login(userId: $user, password: $pass, namespace: $namespace) {
    response {
      accessJWT
    }
  }
}`
	data, err := c.graphqlRequest(query, map[string]any{
		"user":      user,
		"pass":      password,
		"namespace": namespaceID,
	}, "", 0)
	if err != nil {
		return "", err
	}

	var result struct {
		Data struct {
			Login struct {
				Response struct {
					AccessJWT string `json:"accessJWT"`
				} `json:"response"`
			} `json:"login"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", err
	}
	if len(result.Errors) > 0 {
		return "", fmt.Errorf("login failed: %s", result.Errors[0].Message)
	}
	return result.Data.Login.Response.AccessJWT, nil
}

// CreateNamespace creates a new Dgraph namespace and returns its ID.
func (c *Client) CreateNamespace(accessJWT string) (int64, error) {
	const query = `
mutation {
  addNamespace {
    namespaceId
  }
}`
	data, err := c.graphqlRequest(query, nil, accessJWT, 0)
	if err != nil {
		return 0, err
	}

	var result struct {
		Data struct {
			AddNamespace struct {
				NamespaceID int64 `json:"namespaceId"`
			} `json:"addNamespace"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return 0, err
	}
	if len(result.Errors) > 0 {
		return 0, fmt.Errorf("create namespace failed: %s", result.Errors[0].Message)
	}
	return result.Data.AddNamespace.NamespaceID, nil
}

// CreateUser creates a user with the given password inside the namespace
// encoded in the provided accessJWT.
func (c *Client) CreateUser(accessJWT string, user, password string) error {
	const query = `
mutation AddUser($name: String!, $password: String!) {
  addUser(input: [{ name: $name, password: $password }]) {
    user {
      name
    }
  }
}`
	data, err := c.graphqlRequest(query, map[string]any{"name": user, "password": password}, accessJWT, 0)
	if err != nil {
		return err
	}

	var result struct {
		Data struct {
			AddUser struct {
				User []struct {
					Name string `json:"name"`
				} `json:"user"`
			} `json:"addUser"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return err
	}
	if len(result.Errors) > 0 {
		return fmt.Errorf("create user failed: %s", result.Errors[0].Message)
	}
	return nil
}
