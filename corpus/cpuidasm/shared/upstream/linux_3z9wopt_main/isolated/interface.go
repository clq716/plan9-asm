package cpuidmain

// cpuid 执行 CPUID 指令。Go 汇编不便内联，用固定字节序列：
//   0F A2        CPUID        （读 EAX/ECX，回写 EAX/EBX/ECX/EDX）
//   89 D8        MOV EAX,EBX
//   89 D1        MOV ECX,EDX
//   C3           RET          —— 与 cpu.X86 的标准实现一致
//
//go:noescape
func cpuidAsm(ax, cx uint32, out *[4]uint32)
