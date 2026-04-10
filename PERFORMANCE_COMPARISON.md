# RingBuffer 性能对比

## 测试结果

```
BenchmarkAllRingBuffers_SmallReads/MyRingBuffer-12         	42112798	        26.79 ns/op	2388.52 MB/s	       0 B/op	       0 allocs/op
BenchmarkAllRingBuffers_SmallReads/SmallnestRingBuffer-12  	 7651260	       154.4 ns/op	 414.48 MB/s	       0 B/op	       0 allocs/op
BenchmarkAllRingBuffers_SmallReads/BufioReader-12          	47470231	        21.92 ns/op	2919.89 MB/s	       0 B/op	       0 allocs/op

BenchmarkAllRingBuffers_LargeReads/MyRingBuffer-12         	 3591194	       354.1 ns/op	11568.50 MB/s	       0 B/op	       0 allocs/op
BenchmarkAllRingBuffers_LargeReads/SmallnestRingBuffer-12  	 1764436	       905.9 ns/op	4521.57 MB/s	       0 B/op	       0 allocs/op
BenchmarkAllRingBuffers_LargeReads/BufioReader-12          	 1861131	       572.6 ns/op	7153.30 MB/s	       0 B/op	       0 allocs/op

BenchmarkAllRingBuffers_Network/MyRingBuffer-Network-12         	   46372	     30779 ns/op	  48.73 MB/s	   65568 B/op	       2 allocs/op
BenchmarkAllRingBuffers_Network/SmallnestRingBuffer-Network-12  	   17373	     75771 ns/op	  19.80 MB/s	   66447 B/op	       8 allocs/op
BenchmarkAllRingBuffers_Network/BufioReader-Network-12          	   86805	     35722 ns/op	  41.99 MB/s	   65568 B/op	       2 allocs/op

BenchmarkAllRingBuffers_Memory/MyRingBuffer-Memory-12                   	 1000000	      1094 ns/op	    1132 B/op	       2 allocs/op
BenchmarkAllRingBuffers_Memory/SmallnestRingBuffer-Memory-12            	 1000000	      1177 ns/op	    1212 B/op	       2 allocs/op
BenchmarkAllRingBuffers_Memory/BufioReader-Memory-12                    	 2098796	      1023 ns/op	    1162 B/op	       2 allocs/op

BenchmarkAllRingBuffers_HighFrequency/MyRingBuffer-HighFreq-12          	34907455	        39.27 ns/op	 280.11 MB/s	       0 B/op	       0 allocs/op
BenchmarkAllRingBuffers_HighFrequency/SmallnestRingBuffer-HighFreq-12   	 5799782	       237.8 ns/op	  46.25 MB/s	       0 B/op	       0 allocs/op
BenchmarkAllRingBuffers_HighFrequency/BufioReader-HighFreq-12           	49419729	        24.52 ns/op	 448.56 MB/s	       0 B/op	       0 allocs/op
```

## 总结

**大数据(4KB)**: MyRingBuffer 比 bufio 快 61%，比 smallnest 快 156%  
**小数据(64B)**: bufio 获胜  
**内存使用**: MyRingBuffer 最优  
**网络场景**: MyRingBuffer获胜 (48.7MB/s)，bufio次之 (42MB/s)，smallnest垫底 (19.8MB/s)

## 架构

**MyRingBuffer**: 36字节结构体，无锁，位运算，io.Reader自动填充  
**SmallnestRingBuffer**: 105+字节结构体，互斥锁/条件变量，线程安全但慢  
**BufioReader**: 标准库，通用优化

## 适用场景

**MyRingBuffer**: 大文件，慢速IO/网络，单线程，内存敏感  
**BufioReader**: 小数据高频读取，通用场景  
**SmallnestRingBuffer**: 单线程场景不推荐

## 关键发现

- 专用优化在目标场景下胜过通用实现
- 锁开销即使在单线程下也严重影响性能  
- 自动填充机制在慢速IO场景下表现优秀
- 内存布局很重要：3倍小的结构体 = 更好的缓存性能
- 位运算比模运算快，2的幂大小限制值得

运行 `go test -bench=. -benchmem` 重现测试。