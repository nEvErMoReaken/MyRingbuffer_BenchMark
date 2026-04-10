package main

import (
	"bufio"
	"io"
	"strings"
	"testing"
)

// repeatReader for testing - simulates continuous data source
type repeatReader struct {
	b      []byte
	doCopy bool
}

func (r repeatReader) Read(b []byte) (n int, err error) {
	n = len(b)
	for r.doCopy && len(b) > 0 {
		n2 := copy(b, r.b)
		b = b[n2:]
	}
	return n, nil
}

// slowReader simulates real network with latency and fragmentation
type slowReader struct {
	data []byte
	pos  int
}

func (s *slowReader) Read(p []byte) (n int, err error) {
	if s.pos >= len(s.data) {
		return 0, io.EOF
	}
	
	// Simulate network fragmentation - only read partial data each time
	maxRead := len(p)
	if maxRead > 512 { // Simulate network packet fragmentation
		maxRead = 512
	}
	
	available := len(s.data) - s.pos
	if maxRead > available {
		maxRead = available
	}
	
	n = copy(p, s.data[s.pos:s.pos+maxRead])
	s.pos += n
	return n, nil
}

// ============= 三方对比基准测试 =============

// 小数据块对比
func BenchmarkAllRingBuffers_SmallReads(b *testing.B) {
	const dataSize = 64
	data := []byte(strings.Repeat("a", dataSize))
	buf := make([]byte, dataSize)

	b.Run("MyRingBuffer", func(b *testing.B) {
		reader := &repeatReader{b: data, doCopy: true}
		rb, _ := NewRingBuffer(reader, 1024)
		
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			rb.Read(buf)
		}
	})

	b.Run("SmallnestRingBuffer", func(b *testing.B) {
		rb := NewSmallnestRingBuffer(1024)
		
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			rb.Write(data)
			rb.Read(buf)
		}
	})

	b.Run("BufioReader", func(b *testing.B) {
		reader := &repeatReader{b: data, doCopy: true}
		bufReader := bufio.NewReaderSize(reader, 1024)
		
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			bufReader.Read(buf)
		}
	})
}

// 大数据块对比
func BenchmarkAllRingBuffers_LargeReads(b *testing.B) {
	const dataSize = 4096
	data := []byte(strings.Repeat("a", dataSize))
	buf := make([]byte, dataSize)

	b.Run("MyRingBuffer", func(b *testing.B) {
		reader := &repeatReader{b: data, doCopy: true}
		rb, _ := NewRingBuffer(reader, 8192)
		
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			rb.Read(buf)
		}
	})

	b.Run("SmallnestRingBuffer", func(b *testing.B) {
		rb := NewSmallnestRingBuffer(8192)
		
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			rb.Write(data)
			rb.Read(buf)
		}
	})

	b.Run("BufioReader", func(b *testing.B) {
		reader := &repeatReader{b: data, doCopy: true}
		bufReader := bufio.NewReaderSize(reader, 8192)
		
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			bufReader.Read(buf)
		}
	})
}


// 网络场景对比 (慢速IO)
func BenchmarkAllRingBuffers_Network(b *testing.B) {
	const dataSize = 1500
	packetData := make([]byte, dataSize*1000) // 1.5MB
	for i := range packetData {
		packetData[i] = byte(i % 256)
	}
	buf := make([]byte, dataSize)

	b.Run("MyRingBuffer-Network", func(b *testing.B) {
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			reader := &slowReader{data: packetData, pos: 0}
			rb, _ := NewRingBuffer(reader, 65536)
			rb.Read(buf)
		}
	})

	b.Run("SmallnestRingBuffer-Network", func(b *testing.B) {
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			reader := &slowReader{data: packetData, pos: 0}
			rb := NewSmallnestRingBuffer(65536)
			rb.SetBlocking(true)
			
			// 启动填充goroutine
			go func() {
				rb.ReadFrom(reader)
				rb.CloseWriter()
			}()
			
			rb.Read(buf)
		}
	})

	b.Run("BufioReader-Network", func(b *testing.B) {
		b.ResetTimer()
		b.SetBytes(dataSize)
		for i := 0; i < b.N; i++ {
			reader := &slowReader{data: packetData, pos: 0}
			bufReader := bufio.NewReaderSize(reader, 65536)
			bufReader.Read(buf)
		}
	})
}

// 内存使用对比
func BenchmarkAllRingBuffers_Memory(b *testing.B) {
	b.Run("MyRingBuffer-Memory", func(b *testing.B) {
		var rbs []*RingBuffer
		reader := &repeatReader{b: []byte("test"), doCopy: false}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rb, _ := NewRingBuffer(reader, 1024)
			rbs = append(rbs, rb)
		}
		_ = rbs
	})

	b.Run("SmallnestRingBuffer-Memory", func(b *testing.B) {
		var rbs []*SmallnestRingBuffer
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			rb := NewSmallnestRingBuffer(1024)
			rbs = append(rbs, rb)
		}
		_ = rbs
	})

	b.Run("BufioReader-Memory", func(b *testing.B) {
		var readers []*bufio.Reader
		reader := &repeatReader{b: []byte("test"), doCopy: false}
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			bufReader := bufio.NewReaderSize(reader, 1024)
			readers = append(readers, bufReader)
		}
		_ = readers
	})
}

// 高频小读取对比
func BenchmarkAllRingBuffers_HighFrequency(b *testing.B) {
	data := []byte("Hello World")
	buf := make([]byte, 11)

	b.Run("MyRingBuffer-HighFreq", func(b *testing.B) {
		reader := &repeatReader{b: data, doCopy: true}
		rb, _ := NewRingBuffer(reader, 1024)
		
		b.ResetTimer()
		b.SetBytes(11)
		for i := 0; i < b.N; i++ {
			rb.Read(buf)
		}
	})

	b.Run("SmallnestRingBuffer-HighFreq", func(b *testing.B) {
		rb := NewSmallnestRingBuffer(1024)
		
		b.ResetTimer()
		b.SetBytes(11)
		for i := 0; i < b.N; i++ {
			rb.Write(data)
			rb.Read(buf)
		}
	})

	b.Run("BufioReader-HighFreq", func(b *testing.B) {
		reader := &repeatReader{b: data, doCopy: true}
		bufReader := bufio.NewReaderSize(reader, 1024)
		
		b.ResetTimer()
		b.SetBytes(11)
		for i := 0; i < b.N; i++ {
			bufReader.Read(buf)
		}
	})
}