package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/siddharthx9/swiftkube/components/api"
	"github.com/siddharthx9/swiftkube/components/store"
)

const DefaultNamespace = "default"

type APIServer struct {
	store store.Store
}

func NewAPIServer(s store.Store) *APIServer {
	return &APIServer{store: s}
}

func (s *APIServer) Serve(port string) {
	router := gin.Default()

	podsGroup := router.Group("/api/v1/namespaces/:namespace/pods")
	{
		podsGroup.POST("", s.createPodHandlerGin)
		podsGroup.GET("", s.listPodsHandlerGin)
		podsGroup.GET("/:podname", s.getPodHandlerGin)
		podsGroup.PUT("/:podname", s.updatePodHandlerGin)
		podsGroup.DELETE("/:podname", s.deletePodHandlerGin)
	}

	nodesGroup := router.Group("/api/v1/nodes")
	{
		nodesGroup.POST("", s.createNodeHandlerGin)
		nodesGroup.GET("", s.listNodesHandlerGin)
		nodesGroup.GET("/:nodename", s.getNodeHandlerGin)
		nodesGroup.PUT("/:nodename", s.updateNodeHandlerGin)
	}

	log.Printf("API Server starting on port %s using Gin", port)
	if err := router.Run(":" + port); err != nil {
		log.Fatalf("Failed to start Gin server: %v", err)
	}
}

func (s *APIServer) createPodHandlerGin(c *gin.Context) {
	namespace := c.Param("namespace")
	var pod api.Pod
	if err := c.ShouldBindJSON(&pod); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if pod.Name == "" {
		c.JSON(400, gin.H{"error": "Pod name must be provided"})
		return
	}
	pod.Namespace = namespace
	if pod.Namespace == "" {
		pod.Namespace = DefaultNamespace
	}
	pod.Phase = api.PodPending
	pod.NodeName = ""

	if err := s.store.CreatePod(&pod); err != nil {
		log.Printf("Error creating pod %s/%s in store: %v", pod.Namespace, pod.Name, err)
		if strings.Contains(err.Error(), "already exists") {
			c.JSON(409, gin.H{"error": "Failed to create pod: " + err.Error()})
		} else {
			c.JSON(500, gin.H{"error": "Failed to create pod: " + err.Error()})
		}
		return
	}
	log.Printf("Created pod %s/%s", pod.Namespace, pod.Name)
	c.JSON(201, pod)
}

func (s *APIServer) getPodHandlerGin(c *gin.Context) {
	namespace := c.Param("namespace")
	podName := c.Param("podname")
	pod, err := s.store.GetPod(namespace, podName)
	if err != nil {
		c.JSON(404, gin.H{"error": "Pod not found: " + err.Error()})
		return
	}
	c.JSON(200, pod)
}

func (s *APIServer) listPodsHandlerGin(c *gin.Context) {
	namespace := c.Param("namespace")
	pods, err := s.store.ListPods(namespace)
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to list pods: " + err.Error()})
		return
	}
	c.JSON(200, pods)
}

func (s *APIServer) deletePodHandlerGin(c *gin.Context) {
	namespace := c.Param("namespace")
	podName := c.Param("podname")
	if err := s.store.DeletePod(namespace, podName); err != nil {
		log.Printf("Error deleting pod %s/%s from store: %v", namespace, podName, err)
		if strings.Contains(err.Error(), "not found") {
			c.JSON(404, gin.H{"error": "Failed to delete pod: " + err.Error()})
		} else {
			c.JSON(500, gin.H{"error": "Failed to delete pod: " + err.Error()})
		}
		return
	}
	log.Printf("Deleted pod %s/%s", namespace, podName)
	c.JSON(200, gin.H{"message": fmt.Sprintf("Pod %s/%s deleted", namespace, podName)})
}

func (s *APIServer) updatePodHandlerGin(c *gin.Context) {
	namespace := c.Param("namespace")
	podName := c.Param("podname")

	var pod api.Pod
	if err := c.ShouldBindJSON(&pod); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if pod.Name != podName {
		c.JSON(400, gin.H{"error": fmt.Sprintf("Pod name in body (%s) does not match name in URL (%s)", pod.Name, podName)})
		return
	}
	if pod.Namespace != namespace {
		c.JSON(400, gin.H{"error": fmt.Sprintf("Pod namespace in body (%s) does not match namespace in URL (%s)", pod.Namespace, namespace)})
		return
	}

	_, err := s.store.GetPod(namespace, podName)
	if err != nil {
		c.JSON(404, gin.H{"error": fmt.Sprintf("Pod %s/%s not found for update: %s", namespace, podName, err.Error())})
		return
	}

	if err := s.store.UpdatePod(&pod); err != nil {
		log.Printf("Failed to update pod in store: %v", err)
		c.JSON(500, gin.H{"error": "Failed to update pod: " + err.Error()})
		return
	}

	c.JSON(200, pod)
}

func (s *APIServer) createNodeHandlerGin(c *gin.Context) {
	var node api.Node
	if err := c.ShouldBindJSON(&node); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if node.Name == "" {
		c.JSON(400, gin.H{"error": "Node name must be provided"})
		return
	}
	if node.Status == "" {
		node.Status = api.NodeReady
	}

	if err := s.store.CreateNode(&node); err != nil {
		c.JSON(500, gin.H{"error": "Failed to create node: " + err.Error()})
		return
	}
	log.Printf("Registered node %s", node.Name)
	c.JSON(201, node)
}

func (s *APIServer) getNodeHandlerGin(c *gin.Context) {
	nodeName := c.Param("nodename")
	node, err := s.store.GetNode(nodeName)
	if err != nil {
		c.JSON(404, gin.H{"error": "Node not found: " + err.Error()})
		return
	}
	c.JSON(200, node)
}

func (s *APIServer) listNodesHandlerGin(c *gin.Context) {
	nodes, err := s.store.ListNodes()
	if err != nil {
		c.JSON(500, gin.H{"error": "Failed to list nodes: " + err.Error()})
		return
	}
	c.JSON(200, nodes)
}

func (s *APIServer) updateNodeHandlerGin(c *gin.Context) {
	nodeName := c.Param("nodename")
	var updatedNode api.Node

	if err := c.ShouldBindJSON(&updatedNode); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body: " + err.Error()})
		return
	}

	if updatedNode.Name != "" && updatedNode.Name != nodeName {
		c.JSON(400, gin.H{"error": fmt.Sprintf("Node name in body (%s) does not match path (%s)", updatedNode.Name, nodeName)})
		return
	}
	updatedNode.Name = nodeName

	_, err := s.store.GetNode(nodeName)
	if err != nil {
		c.JSON(404, gin.H{"error": "Node not found for update: " + err.Error()})
		return
	}

	if err := s.store.UpdateNode(&updatedNode); err != nil {
		c.JSON(500, gin.H{"error": "Failed to update node: " + err.Error()})
		return
	}
	log.Printf("Updated node %s", updatedNode.Name)
	c.JSON(200, updatedNode)
}

func main() {
	gin.SetMode(gin.ReleaseMode)
	dataStore := store.NewInMemoryStore()
	server := NewAPIServer(dataStore)
	server.Serve("8080")
}
