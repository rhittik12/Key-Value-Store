package hashring

import (
	"fmt"
	"hash/fnv"
	"sort"
	"sync"
)

const virtualNodesPerNode = 450

type HashRing struct {
	mu           sync.RWMutex
	sortedHashes []uint32
	hashToNode   map[uint32]string
}

func NewHashRing() *HashRing {

	sortedHashes := []uint32{}
	hashToNode := make(map[uint32]string)

	return &HashRing{
		sortedHashes: sortedHashes,
		hashToNode:   hashToNode,
	}
}

func hashString(s string) uint32 { //hashCalculatore process

	h := fnv.New32a()
	h.Write([]byte(s))
	return h.Sum32()
}

func (r *HashRing) AddNode(nodeID string) {
	r.mu.Lock()
	defer r.mu.Unlock()

	for i := 0; i < virtualNodesPerNode; i++ {
		virtualID := fmt.Sprintf("%s#%d", nodeID, i)
		hashVirtualID := hashString(virtualID)

		index := sort.Search(len(r.sortedHashes), func(j int) bool {
			return r.sortedHashes[j] >= hashVirtualID
		})

		r.sortedHashes = append(r.sortedHashes, 0)
		copy(r.sortedHashes[index+1:], r.sortedHashes[index:])
		r.sortedHashes[index] = hashVirtualID

		r.hashToNode[hashVirtualID] = nodeID
	}
}

func (r *HashRing) RemoveNode(nodeID string) {

	r.mu.Lock()
	defer r.mu.Unlock()
	newSortedHashes := make([]uint32, 0, len(r.sortedHashes))
	for _, hash := range r.sortedHashes {
		if r.hashToNode[hash] != nodeID {
			newSortedHashes = append(newSortedHashes, hash)
		} else {
			delete(r.hashToNode, hash)
		}
	}
	r.sortedHashes = newSortedHashes
}

func (r *HashRing) GetNode(key string) (string, error) {

	r.mu.RLock()
	defer r.mu.RUnlock()
	if len(r.sortedHashes) == 0 {
		return "", fmt.Errorf("hash ring is empty")
	}

	hashKey := hashString(key)
	index := sort.Search(len(r.sortedHashes), func(i int) bool {
		return r.sortedHashes[i] >= hashKey
	})
	if index == len(r.sortedHashes) {
		index = 0
	}
	nodeID := r.hashToNode[r.sortedHashes[index]]
	return nodeID, nil
}
