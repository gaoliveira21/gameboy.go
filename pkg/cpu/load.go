package cpu

func (gbz *GBZ80) ldr8n8(r *uint8) {
	n := gbz.mem.Read(gbz.pc)
	gbz.pc++

	*r = n
}

func (gbz *GBZ80) ldrpn16(rh, rl *uint8) {
	lb := gbz.mem.Read(gbz.pc)
	gbz.pc++

	hb := gbz.mem.Read(gbz.pc)
	gbz.pc++

	*rh, *rl = hb, lb
}

func (gbz *GBZ80) ldrpr8(rh, rl, rt *uint8, inc int) {
	addr := uint16(*rh)<<8 | uint16(*rl)
	gbz.mem.Write(addr, *rt)

	incPair(rh, rl, inc)
}

func (gbz *GBZ80) ldr8rp(rt, rh, rl *uint8, inc int) {
	addr := uint16(*rh)<<8 | uint16(*rl)
	*rt = gbz.mem.Read(addr)

	incPair(rh, rl, inc)
}

func incPair(rh, rl *uint8, inc int) {
	switch {
	case inc > 0:
		*rl++
		if *rl == 0 {
			*rh++
		}
	case inc < 0:
		if *rl == 0 {
			*rh--
		}
		*rl--
	}
}

func (gbz *GBZ80) ldr8r8(rdst, rsrc *uint8) {
	*rdst = *rsrc
}
