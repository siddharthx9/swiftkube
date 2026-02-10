package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

type Client struct {
	baseURL    *url.URL
	httpClient *http.Client
}

func NewClient(baseURLStr string) (*Client, error) {
	baseURL, err := url.Parse(baseURLStr)
	if err != nil {
		return nil, fmt.Errorf("parsing base URL: %w", err)
	}
	return &Client{
		baseURL:    baseURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (c *Client) buildURL(pathSegments ...string) string {
	finalPath := c.baseURL.Path
	for _, segment := range pathSegments {
		finalPath = fmt.Sprintf("%s/%s", finalPath, segment)
	}
	u := *c.baseURL
	u.Path = finalPath
	return u.String()
}

func (c *Client) GetBaseURL() string {
	return c.baseURL.String()
}

func (c *Client) CreateNode(node *Node) (*Node, error) {
	urlStr := c.buildURL("api", "v1", "nodes")

	body, err := json.Marshal(node)
	if err != nil {
		return nil, fmt.Errorf("marshalling node: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, urlStr, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("server returned non-Created status for create node: %d", resp.StatusCode)
	}

	var createdNode Node
	if err := json.NewDecoder(resp.Body).Decode(&createdNode); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &createdNode, nil
}

func (c *Client) UpdateNode(node *Node) error {
	if node.Name == "" {
		return fmt.Errorf("node name must be specified for update")
	}
	urlStr := c.buildURL("api", "v1", "nodes", node.Name)

	body, err := json.Marshal(node)
	if err != nil {
		return fmt.Errorf("marshalling node: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, urlStr, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned non-OK status for update node: %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) ListPods(namespace string, phase PodPhase) ([]Pod, error) {
	urlStr := c.buildURL("api", "v1", "namespaces", namespace, "pods")
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned non-OK status: %d", resp.StatusCode)
	}

	var allPods []Pod
	if err := json.NewDecoder(resp.Body).Decode(&allPods); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if phase == "" {
		return allPods, nil
	}

	var filteredPods []Pod
	for _, pod := range allPods {
		if pod.Phase == phase {
			filteredPods = append(filteredPods, pod)
		}
	}
	return filteredPods, nil
}

func (c *Client) ListNodes(status NodeStatus) ([]Node, error) {
	urlStr := c.buildURL("api", "v1", "nodes")
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned non-OK status: %d", resp.StatusCode)
	}

	var allNodes []Node
	if err := json.NewDecoder(resp.Body).Decode(&allNodes); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}

	if status == "" {
		return allNodes, nil
	}

	var filteredNodes []Node
	for _, node := range allNodes {
		if node.Status == status {
			filteredNodes = append(filteredNodes, node)
		}
	}
	return filteredNodes, nil
}

func (c *Client) UpdatePod(pod *Pod) error {
	urlStr := c.buildURL("api", "v1", "namespaces", pod.Namespace, "pods", pod.Name)

	body, err := json.Marshal(pod)
	if err != nil {
		return fmt.Errorf("marshalling pod: %w", err)
	}

	req, err := http.NewRequest(http.MethodPut, urlStr, bytes.NewBuffer(body))
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("server returned non-OK status for update: %d", resp.StatusCode)
	}
	return nil
}

func (c *Client) GetNode(name string) (*Node, error) {
	urlStr := c.buildURL("api", "v1", "nodes", name)
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request for get node: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request for get node: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("node %s not found", name)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned non-OK status for get node: %d", resp.StatusCode)
	}

	var node Node
	if err := json.NewDecoder(resp.Body).Decode(&node); err != nil {
		return nil, fmt.Errorf("decoding node response: %w", err)
	}
	return &node, nil
}

func (c *Client) CreatePod(namespace string, pod *Pod) (*Pod, error) {
	if namespace == "" {
		namespace = "default"
	}
	urlStr := c.buildURL("api", "v1", "namespaces", namespace, "pods")

	body, err := json.Marshal(pod)
	if err != nil {
		return nil, fmt.Errorf("marshalling pod: %w", err)
	}

	req, err := http.NewRequest(http.MethodPost, urlStr, bytes.NewBuffer(body))
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return nil, fmt.Errorf("server returned non-Created status for create pod: %d", resp.StatusCode)
	}

	var createdPod Pod
	if err := json.NewDecoder(resp.Body).Decode(&createdPod); err != nil {
		return nil, fmt.Errorf("decoding response: %w", err)
	}
	return &createdPod, nil
}

func (c *Client) GetPod(namespace, name string) (*Pod, error) {
	if namespace == "" {
		namespace = "default"
	}
	urlStr := c.buildURL("api", "v1", "namespaces", namespace, "pods", name)
	req, err := http.NewRequest(http.MethodGet, urlStr, nil)
	if err != nil {
		return nil, fmt.Errorf("creating request for get pod: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("executing request for get pod: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("pod %s/%s not found", namespace, name)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("server returned non-OK status for get pod: %d", resp.StatusCode)
	}

	var pod Pod
	if err := json.NewDecoder(resp.Body).Decode(&pod); err != nil {
		return nil, fmt.Errorf("decoding pod response: %w", err)
	}
	return &pod, nil
}

func (c *Client) DeletePod(namespace, name string) error {
	if namespace == "" {
		namespace = "default"
	}
	urlStr := c.buildURL("api", "v1", "namespaces", namespace, "pods", name)

	req, err := http.NewRequest(http.MethodDelete, urlStr, nil)
	if err != nil {
		return fmt.Errorf("creating request for delete pod: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("executing request for delete pod: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		return fmt.Errorf("server returned non-OK status for delete pod: %d", resp.StatusCode)
	}
	return nil
}
