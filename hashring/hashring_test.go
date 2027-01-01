package hashring

import (
	"fmt"
	"sync"
	"testing"
)

func TestGetNodeEmptyRing(t *testing.T) {
	r := NewHashRing()

	_, err := r.GetNode("somekey")
	if err == nil {
		t.Fatal("expected an error getting a node from an empty ring, got nil")
	}
}

func TestGetNodeDeterministic(t *testing.T) {
	r := NewHashRing()
	r.AddNode("nodeA")
	r.AddNode("nodeB")
	r.AddNode("nodeC")

	first, err := r.GetNode("user:1")
	if err != nil {
		t.Fatalf("GetNode failed: %v", err)
	}

	for i := 0; i < 100; i++ {
		again, err := r.GetNode("user:1")
		if err != nil {
			t.Fatalf("GetNode failed on repeat: %v", err)
		}
		if again != first {
			t.Fatalf("GetNode returned different nodes for the same key: %q then %q", first, again)
		}
	}
}

func TestDistributionAcrossNodes(t *testing.T) {
	r := NewHashRing()
	r.AddNode("nodeA")
	r.AddNode("nodeB")
	r.AddNode("nodeC")

	counts := map[string]int{}
	const numKeys = 10000

	for i := 0; i < numKeys; i++ {
		key := fmt.Sprintf("key-%d", i)
		node, err := r.GetNode(key)
		if err != nil {
			t.Fatalf("GetNode failed: %v", err)
		}
		counts[node]++
	}

	if len(counts) != 3 {
		t.Fatalf("expected all 3 nodes to receive at least one key, got %d nodes: %+v", len(counts), counts)
	}

	expected := numKeys / 3
	for node, count := range counts {
		deviation := float64(count-expected) / float64(expected)
		if deviation < -0.2 || deviation > 0.2 {
			t.Errorf("node %q got %d keys, expected roughly %d (within 20%%), distribution is too skewed: %+v", node, count, expected, counts)
		}
	}
}

func TestRemoveNodeRemovesAllVirtualPoints(t *testing.T) {
	r := NewHashRing()
	r.AddNode("nodeA")
	r.AddNode("nodeB")

	r.RemoveNode("nodeA")

	for i := 0; i < 200; i++ {
		key := fmt.Sprintf("key-%d", i)
		node, err := r.GetNode(key)
		if err != nil {
			t.Fatalf("GetNode failed: %v", err)
		}
		if node == "nodeA" {
			t.Fatalf("key %q still routed to nodeA after RemoveNode, a virtual point was likely left behind", key)
		}
	}
}

func TestConcurrentAddGetRemove(t *testing.T) {
	r := NewHashRing()
	r.AddNode("nodeA")

	var wg sync.WaitGroup

	for i := 0; i < 50; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			nodeName := fmt.Sprintf("node%d", i)
			r.AddNode(nodeName)
		}(i)
	}

	for i := 0; i < 200; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			key := fmt.Sprintf("key-%d", i)
			r.GetNode(key)
		}(i)
	}

	wg.Wait()
}
