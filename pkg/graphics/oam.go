package graphics

type OAMAttributes struct {
	priority   uint8
	yFlip      uint8
	xFlip      uint8
	dmgPalette uint8
	bank       uint8
	cgbPalette uint8
}

type OAMEntry struct {
	yPos  uint8
	xPos  uint8
	index uint8
	attrs *OAMAttributes
}

func NewOAMEntry(yPos uint8, xPos uint8, index uint8, attrs uint8) *OAMEntry {
	return &OAMEntry{
		yPos:  yPos,
		xPos:  xPos,
		index: index,
		attrs: decodeAttrs(attrs),
	}
}

func decodeAttrs(attrsByte uint8) *OAMAttributes {
	return &OAMAttributes{
		cgbPalette: attrsByte & 0x07,
		bank:       (attrsByte & 0x08) >> 3,
		dmgPalette: (attrsByte & 0x10) >> 4,
		xFlip:      (attrsByte & 0x20) >> 5,
		yFlip:      (attrsByte & 0x40) >> 6,
		priority:   (attrsByte & 0x80) >> 7,
	}
}
