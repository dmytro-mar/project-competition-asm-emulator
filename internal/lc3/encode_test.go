package lc3_test

func field(v int, width uint) uint32 { return uint32(v) & (1<<width - 1) }

func addReg(dr, sr1, sr2 int) uint32 {
	return 0x1000 | field(dr, 3)<<9 | field(sr1, 3)<<6 | field(sr2, 3)
}
func addImm(dr, sr1, imm int) uint32 {
	return 0x1000 | field(dr, 3)<<9 | field(sr1, 3)<<6 | 1<<5 | field(imm, 5)
}
func andReg(dr, sr1, sr2 int) uint32 {
	return 0x5000 | field(dr, 3)<<9 | field(sr1, 3)<<6 | field(sr2, 3)
}
func andImm(dr, sr1, imm int) uint32 {
	return 0x5000 | field(dr, 3)<<9 | field(sr1, 3)<<6 | 1<<5 | field(imm, 5)
}
func not(dr, sr int) uint32           { return 0x903F | field(dr, 3)<<9 | field(sr, 3)<<6 }
func br(n, z, p bool, off int) uint32 { return flag(n)<<11 | flag(z)<<10 | flag(p)<<9 | field(off, 9) }
func jmp(base int) uint32             { return 0xC000 | field(base, 3)<<6 }
func jsr(off int) uint32              { return 0x4800 | field(off, 11) }
func jsrr(base int) uint32            { return 0x4000 | field(base, 3)<<6 }
func ld(dr, off int) uint32           { return 0x2000 | field(dr, 3)<<9 | field(off, 9) }
func ldi(dr, off int) uint32          { return 0xA000 | field(dr, 3)<<9 | field(off, 9) }
func ldr(dr, base, off int) uint32 {
	return 0x6000 | field(dr, 3)<<9 | field(base, 3)<<6 | field(off, 6)
}
func lea(dr, off int) uint32 { return 0xE000 | field(dr, 3)<<9 | field(off, 9) }
func st(sr, off int) uint32  { return 0x3000 | field(sr, 3)<<9 | field(off, 9) }
func sti(sr, off int) uint32 { return 0xB000 | field(sr, 3)<<9 | field(off, 9) }
func str(sr, base, off int) uint32 {
	return 0x7000 | field(sr, 3)<<9 | field(base, 3)<<6 | field(off, 6)
}
func trap(vector int) uint32 { return 0xF000 | field(vector, 8) }

func flag(b bool) uint32 {
	if b {
		return 1
	}

	return 0
}
