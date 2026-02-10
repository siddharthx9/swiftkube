---

# swiftkube\

A minimal, educational implementation of Kubernetes written in **Go**.
This project demonstrates how core Kubernetes components work together at a high level.

## What it Includes

* **API Server** – REST API to manage Pods and Nodes
* **Scheduler** – Assigns Pods to Nodes
* **swiftkubelet** – Simulates running Pods on a Node
* **swiftkubectl** – Simple CLI to interact with the cluster

## Purpose

This project is **for learning only**.
It focuses on understanding Kubernetes internals like:

* Control plane components
* Pod scheduling
* Reconciliation loops

It does **not** run real containers and uses **in-memory storage**.
