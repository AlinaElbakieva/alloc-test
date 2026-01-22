package main

import (
	"fmt"
)

// Span
type Span struct {
	start      int
	objectSize int
	capacity   int
	allocBits  []bool
	freeCount  int
}

// Heap
type Heap struct {
	memory []byte
	spans  []*Span
}

// NewHeap
func NewHeap(size int) *Heap {
	return &Heap{
		memory: make([]byte, size),
		spans:  []*Span{},
	}
}

// Dump
func (h *Heap) Dump() {
	fmt.Printf("Heap total size: %d bytes\n", len(h.memory))
	fmt.Printf("Number of spans: %d\n\n", len(h.spans))

	for i, span := range h.spans {
		fmt.Printf("Span %d:\n", i)
		fmt.Printf(" start: %d, objectSize: %d, capacity: %d, freeCount: %d\n",
			span.start, span.objectSize, span.capacity, span.freeCount)
		fmt.Print(" bitmap: ")
		for _, bit := range span.allocBits {
			if bit {
				fmt.Print("1")
			} else {
				fmt.Print("0")
			}
		}
	}
}

// newSpan
func (h *Heap) newSpan(objectSize, capacity int) *Span {
	spanSize := objectSize * capacity
	start := 0
	if len(h.spans) > 0 {
		last := h.spans[len(h.spans)-1]
		start = last.start + last.objectSize*last.capacity
	}

	if start+spanSize > len(h.memory) {
		return nil
	}

	span := &Span{
		start:      start,
		objectSize: objectSize,
		capacity:   capacity,
		allocBits:  make([]bool, capacity),
		freeCount:  capacity,
	}

	h.spans = append(h.spans, span)
	return span
}

// Alloc
func (h *Heap) Alloc(size int) (ptr int, ok bool) {
	for _, span := range h.spans {
		if span.objectSize >= size && span.freeCount > 0 {
			for i, used := range span.allocBits {
				if !used {
					span.allocBits[i] = true
					span.freeCount--
					ptr = span.start + i*span.objectSize
					return ptr, true
				}
			}
		}
	}
	return 0, false
}

// Free
func (h *Heap) Free(ptr int) bool {
	for _, span := range h.spans {
		if ptr >= span.start && ptr < span.start+span.objectSize*span.capacity {
			index := (ptr - span.start) / span.objectSize
			if !span.allocBits[index] {
				return false
			}
			span.allocBits[index] = false
			span.freeCount++
			return true
		}
	}
	return false
}

func main() {
	heap := NewHeap(1024)

	heap.newSpan(32, 4)
	heap.newSpan(64, 2)
	heap.newSpan(16, 8)

	heap.Dump()
	p1, _ := heap.Alloc(32)
	p2, _ := heap.Alloc(32)
	_, _ = heap.Alloc(64)
	heap.Dump()
	heap.Free(p2)
	heap.Free(p1)
	heap.Dump()
}
