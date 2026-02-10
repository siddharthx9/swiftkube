package main

import (
	"flag"
	"github.com/siddharthx9/swiftkube/components/api"
	"log"
	"time"
)

const DefaultNamespace = "default"

var nextNodeIndex = 0

func schedulePods(client *api.Client) {
	pendingPods, err := client.ListPods(DefaultNamespace, api.PodPending)
	if err != nil {
		log.Printf("Error fetching pending pods: %v", err)
		return
	}

	if len(pendingPods) == 0 {
		log.Println("No pending pods to schedule.")
		return
	}
	log.Printf("Found %d pending pods.", len(pendingPods))

	readyNodes, err := client.ListNodes(api.NodeReady)
	if err != nil {
		log.Printf("Error fetching ready nodes: %v", err)
		return
	}

	if len(readyNodes) == 0 {
		log.Println("No ready nodes available to schedule pods.")
		return
	}
	log.Printf("Found %d ready nodes.", len(readyNodes))

	for _, pod := range pendingPods {
		if pod.DeletionTimestamp != nil {
			log.Printf("Scheduler: Skipping pod %s/%s as it is marked for deletion.", pod.Namespace, pod.Name)
			continue
		}

		if len(readyNodes) == 0 {
			log.Printf("No ready nodes left to schedule pod %s/%s", pod.Namespace, pod.Name)
			continue
		}
		selectedNode := readyNodes[nextNodeIndex%len(readyNodes)]
		nextNodeIndex++

		podToUpdate := pod
		podToUpdate.NodeName = selectedNode.Name
		podToUpdate.Phase = api.PodScheduled

		log.Printf("Attempting to schedule pod %s/%s to node %s", podToUpdate.Namespace, podToUpdate.Name, selectedNode.Name)

		if err := client.UpdatePod(&podToUpdate); err != nil {
			log.Printf("Error updating pod %s/%s: %v", podToUpdate.Namespace, podToUpdate.Name, err)
		} else {
			log.Printf("Successfully scheduled pod %s/%s to node %s", podToUpdate.Namespace, podToUpdate.Name, selectedNode.Name)
		}
	}
}

func main() {
	apiServerURL := flag.String("apiserver", "http://localhost:8080", "URL of the API server")
	scheduleInterval := flag.Duration("interval", 5*time.Second, "Scheduling interval")
	flag.Parse()

	log.Printf("Scheduler starting. Connecting to API server at %s", *apiServerURL)

	client, err := api.NewClient(*apiServerURL)
	if err != nil {
		log.Fatalf("Failed to create API client: %v", err)
	}

	log.Printf("Scheduler connected. Starting scheduling loop with interval %v.", *scheduleInterval)

	for {
		schedulePods(client)
		time.Sleep(*scheduleInterval)
	}
}
