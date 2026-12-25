package spotifyclean

import "encoding/binary"

func blockTransform(state *[744]byte, out *[16]byte) {
	var uVar1, uVar10, uVar11, uVar12, uVar13, uVar14, uVar15, uVar16, uVar17, uVar2, uVar3, uVar5, uVar6, uVar7, uVar8, uVar9 uint32
	var local_68 uint8
	uVar10 = stateWord(state, 1)
	uVar11 = stateWord(state, 3)
	uVar7 = stateWord(state, 2)
	uVar13 = stateWord(state, 0)
	uVar9 =
		table(0x5d8570, uVar7 >> 8 & 0xff) ^
		table(0x5d8170, uVar7 & 0xff) ^
		table(0x5d8970, (uVar7 >> 0xe & 0x3fc) / 4) ^
		table(0x5d8d70, uVar7 >> 0x18) ^
		stateWord(state, 6)
	uVar7 =
		table(0x5d6570, uVar13 >> 8 & 0xff) ^
		table(0x5d6170, uVar13 & 0xff) ^
		table(0x5d6970, (uVar13 >> 0xe & 0x3fc) / 4) ^
		table(0x5d6d70, uVar13 >> 0x18) ^
		stateWord(state, 5)
	uVar10 =
		table(0x5d7570, uVar10 >> 8 & 0xff) ^
		table(0x5d7170, uVar10 & 0xff) ^
		table(0x5d7970, (uVar10 >> 0xe & 0x3fc) / 4) ^
		table(0x5d7d70, uVar10 >> 0x18) ^
		stateWord(state, 7)
	uVar11 =
		table(0x5d9570, uVar11 >> 8 & 0xff) ^
		table(0x5d9170, uVar11 & 0xff) ^
		table(0x5d9970, (uVar11 >> 0xe & 0x3fc) / 4) ^
		table(0x5d9d70, uVar11 >> 0x18) ^
		stateWord(state, 4)
	uVar16 =
		table(0x5da570, uVar7 & 0xff) ^
		table(0x5da170, uVar7 >> 0x18) ^
		table(0x5da970, uVar7 >> 8 & 0xff) ^
		table(0x5dad70, (uVar7 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 10)
	uVar13 =
		table(0x5db570, uVar10 & 0xff) ^
		table(0x5db170, uVar10 >> 0x18) ^
		table(0x5db970, uVar10 >> 8 & 0xff) ^
		table(0x5dbd70, (uVar10 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 8)
	uVar10 =
		table(0x5dd570, uVar11 & 0xff) ^
		table(0x5dd170, uVar11 >> 0x18) ^
		table(0x5dd970, uVar11 >> 8 & 0xff) ^
		table(0x5ddd70, (uVar11 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0xb)
	uVar11 =
		table(0x5dc570, uVar9 & 0xff) ^
		table(0x5dc170, uVar9 >> 0x18) ^
		table(0x5dc970, uVar9 >> 8 & 0xff) ^
		table(0x5dcd70, (uVar9 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 9)
	uVar14 =
		table(0x5de570, uVar13 >> 8 & 0xff) ^
		table(0x5de170, uVar16 >> 0x18) ^
		table(0x5de970, uVar11 >> 0x18) ^
		table(0x5ded70, uVar10 >> 0x18) ^
		stateWord(state, 0xc)
	uVar12 =
		table(0x5df570, (uVar11 >> 0xe & 0x3fc) / 4) ^
		table(0x5df170, uVar13 & 0xff) ^
		table(0x5df970, (uVar10 >> 0xe & 0x3fc) / 4) ^
		table(0x5dfd70, (uVar16 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0xd)
	uVar7 =
		table(0x5e1570, uVar16 & 0xff) ^
		table(0x5e1170, uVar10 & 0xff) ^
		table(0x5e1970, (uVar13 >> 0xe & 0x3fc) / 4) ^
		table(0x5e1d70, uVar11 & 0xff) ^
		stateWord(state, 0xf)
	uVar10 =
		table(0x5e0570, uVar10 >> 8 & 0xff) ^
		table(0x5e0170, uVar11 >> 8 & 0xff) ^
		table(0x5e0970, uVar16 >> 8 & 0xff) ^
		table(0x5e0d70, uVar13 >> 0x18) ^
		stateWord(state, 0xe)
	uVar13 =
		table(0x5e3570, uVar10 >> 0x18) ^
		table(0x5e3170, uVar12 >> 8 & 0xff) ^
		table(0x5e3970, uVar7 & 0xff) ^
		table(0x5e3d70, uVar14 & 0xff) ^
		stateWord(state, 0x10)
	uVar9 =
		table(0x5e2570, (uVar12 >> 0xe & 0x3fc) / 4) ^
		table(0x5e2170, uVar14 >> 8 & 0xff) ^
		table(0x5e2970, uVar10 & 0xff) ^
		table(0x5e2d70, uVar7 >> 8 & 0xff) ^
		stateWord(state, 0x12)
	uVar11 =
		table(0x5e4570, uVar7 >> 0x18) ^
		table(0x5e4170, (uVar10 >> 0xe & 0x3fc) / 4) ^
		table(0x5e4970, uVar14 >> 0x18) ^
		table(0x5e4d70, uVar12 & 0xff) ^
		stateWord(state, 0x13)
	uVar7 =
		table(0x5e5570, (uVar14 >> 0xe & 0x3fc) / 4) ^
		table(0x5e5170, (uVar7 >> 0xe & 0x3fc) / 4) ^
		table(0x5e5970, uVar12 >> 0x18) ^
		table(0x5e5d70, uVar10 >> 8 & 0xff) ^
		stateWord(state, 0x11)
	uVar12 =
		table(0x5e8570, uVar7 >> 8 & 0xff) ^
		table(0x5e8170, uVar11 >> 8 & 0xff) ^
		table(0x5e8970, uVar9 >> 8 & 0xff) ^
		table(0x5e8d70, (uVar13 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x15)
	uVar14 =
		table(0x5e9570, uVar9 & 0xff) ^
		table(0x5e9170, uVar7 & 0xff) ^
		table(0x5e9970, uVar13 >> 8 & 0xff) ^
		table(0x5e9d70, uVar11 & 0xff) ^
		stateWord(state, 0x17)
	uVar10 =
		table(0x5e6570, uVar13 & 0xff) ^
		table(0x5e6170, uVar9 >> 0x18) ^
		table(0x5e6970, uVar11 >> 0x18) ^
		table(0x5e6d70, uVar7 >> 0x18) ^
		stateWord(state, 0x16)
	uVar11 =
		table(0x5e7570, (uVar11 >> 0xe & 0x3fc) / 4) ^
		table(0x5e7170, uVar13 >> 0x18) ^
		table(0x5e7970, (uVar7 >> 0xe & 0x3fc) / 4) ^
		table(0x5e7d70, (uVar9 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x14)
	uVar13 =
		table(0x5e1570, uVar10 & 0xff) ^
		table(0x5e1170, uVar14 >> 8 & 0xff) ^
		table(0x5e1970, (uVar11 >> 0xe & 0x3fc) / 4) ^
		table(0x5e1d70, uVar12 >> 8 & 0xff) ^
		stateWord(state, 0x1a)
	uVar9 =
		table(0x5de570, uVar11 >> 8 & 0xff) ^
		table(0x5de170, uVar10 >> 0x18) ^
		table(0x5de970, uVar12 & 0xff) ^
		table(0x5ded70, uVar14 & 0xff) ^
		stateWord(state, 0x1b)
	uVar7 =
		table(0x5df570, uVar12 >> 0x18) ^
		table(0x5df170, uVar11 & 0xff) ^
		table(0x5df970, uVar14 >> 0x18) ^
		table(0x5dfd70, (uVar10 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x18)
	uVar11 =
		table(0x5e0570, (uVar14 >> 0xe & 0x3fc) / 4) ^
		table(0x5e0170, (uVar12 >> 0xe & 0x3fc) / 4) ^
		table(0x5e0970, uVar10 >> 8 & 0xff) ^
		table(0x5e0d70, uVar11 >> 0x18) ^
		stateWord(state, 0x19)
	uVar14 =
		table(0x5e5570, (uVar9 >> 0xe & 0x3fc) / 4) ^
		table(0x5e5170, (uVar13 >> 0xe & 0x3fc) / 4) ^
		table(0x5e5970, uVar7 >> 0x18) ^
		table(0x5e5d70, uVar11 >> 8 & 0xff) ^
		stateWord(state, 0x1c)
	uVar10 =
		table(0x5e3570, uVar11 >> 0x18) ^
		table(0x5e3170, uVar7 >> 8 & 0xff) ^
		table(0x5e3970, uVar13 & 0xff) ^
		table(0x5e3d70, uVar9 & 0xff) ^
		stateWord(state, 0x1d)
	uVar12 =
		table(0x5e4570, uVar13 >> 0x18) ^
		table(0x5e4170, (uVar11 >> 0xe & 0x3fc) / 4) ^
		table(0x5e4970, uVar9 >> 0x18) ^
		table(0x5e4d70, uVar7 & 0xff) ^
		stateWord(state, 0x1e)
	uVar13 =
		table(0x5e2570, (uVar7 >> 0xe & 0x3fc) / 4) ^
		table(0x5e2170, uVar9 >> 8 & 0xff) ^
		table(0x5e2970, uVar11 & 0xff) ^
		table(0x5e2d70, uVar13 >> 8 & 0xff) ^
		stateWord(state, 0x1f)
	local_68 = uint8(uVar14)
	uVar11 =
		table(0x5e9570, uVar13 & 0xff) ^
		table(0x5e9170, uint32(local_68)) ^
		table(0x5e9970, uVar10 >> 8 & 0xff) ^
		table(0x5e9d70, uVar12 & 0xff) ^
		stateWord(state, 0x22)
	uVar9 =
		table(0x5e8570, uVar14 >> 8 & 0xff) ^
		table(0x5e8170, uVar12 >> 8 & 0xff) ^
		table(0x5e8970, uVar13 >> 8 & 0xff) ^
		table(0x5e8d70, (uVar10 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x21)
	uVar7 =
		table(0x5e6570, uVar10 & 0xff) ^
		table(0x5e6170, uVar13 >> 0x18) ^
		table(0x5e6970, uVar12 >> 0x18) ^
		table(0x5e6d70, uVar14 >> 0x18) ^
		stateWord(state, 0x20)
	uVar10 =
		table(0x5e7570, (uVar12 >> 0xe & 0x3fc) / 4) ^
		table(0x5e7170, uVar10 >> 0x18) ^
		table(0x5e7970, (uVar14 >> 0xe & 0x3fc) / 4) ^
		table(0x5e7d70, (uVar13 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x23)
	uVar14 =
		table(0x5de570, uVar10 >> 8 & 0xff) ^
		table(0x5de170, uVar7 >> 0x18) ^
		table(0x5de970, uVar9 & 0xff) ^
		table(0x5ded70, uVar11 & 0xff) ^
		stateWord(state, 0x24)
	uVar13 =
		table(0x5e1570, uVar7 & 0xff) ^
		table(0x5e1170, uVar11 >> 8 & 0xff) ^
		table(0x5e1970, (uVar10 >> 0xe & 0x3fc) / 4) ^
		table(0x5e1d70, uVar9 >> 8 & 0xff) ^
		stateWord(state, 0x26)
	uVar12 =
		table(0x5df570, uVar9 >> 0x18) ^
		table(0x5df170, uVar10 & 0xff) ^
		table(0x5df970, uVar11 >> 0x18) ^
		table(0x5dfd70, (uVar7 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x27)
	uVar10 =
		table(0x5e0570, (uVar11 >> 0xe & 0x3fc) / 4) ^
		table(0x5e0170, (uVar9 >> 0xe & 0x3fc) / 4) ^
		table(0x5e0970, uVar7 >> 8 & 0xff) ^
		table(0x5e0d70, uVar10 >> 0x18) ^
		stateWord(state, 0x25)
	uVar7 =
		table(0x5e4570, uVar13 >> 0x18) ^
		table(0x5e4170, (uVar10 >> 0xe & 0x3fc) / 4) ^
		table(0x5e4970, uVar14 >> 0x18) ^
		table(0x5e4d70, uVar12 & 0xff) ^
		stateWord(state, 0x29)
	uVar9 =
		table(0x5e2570, (uVar12 >> 0xe & 0x3fc) / 4) ^
		table(0x5e2170, uVar14 >> 8 & 0xff) ^
		table(0x5e2970, uVar10 & 0xff) ^
		table(0x5e2d70, uVar13 >> 8 & 0xff) ^
		stateWord(state, 0x2a)
	uVar11 =
		table(0x5e3570, uVar10 >> 0x18) ^
		table(0x5e3170, uVar12 >> 8 & 0xff) ^
		table(0x5e3970, uVar13 & 0xff) ^
		table(0x5e3d70, uVar14 & 0xff) ^
		stateWord(state, 0x28)
	uVar10 =
		table(0x5e5570, (uVar14 >> 0xe & 0x3fc) / 4) ^
		table(0x5e5170, (uVar13 >> 0xe & 0x3fc) / 4) ^
		table(0x5e5970, uVar12 >> 0x18) ^
		table(0x5e5d70, uVar10 >> 8 & 0xff) ^
		stateWord(state, 0x2b)
	uVar17 =
		table(0x5e6570, uVar11 & 0xff) ^
		table(0x5e6170, uVar9 >> 0x18) ^
		table(0x5e6970, uVar7 >> 0x18) ^
		table(0x5e6d70, uVar10 >> 0x18) ^
		stateWord(state, 0x2c)
	uVar8 =
		table(0x5e9570, uVar9 & 0xff) ^
		table(0x5e9170, uVar10 & 0xff) ^
		table(0x5e9970, uVar11 >> 8 & 0xff) ^
		table(0x5e9d70, uVar7 & 0xff) ^
		stateWord(state, 0x2f)
	uVar5 =
		table(0x5e7570, (uVar7 >> 0xe & 0x3fc) / 4) ^
		table(0x5e7170, uVar11 >> 0x18) ^
		table(0x5e7970, (uVar10 >> 0xe & 0x3fc) / 4) ^
		table(0x5e7d70, (uVar9 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x2e)
	uVar15 =
		table(0x5e8570, uVar10 >> 8 & 0xff) ^
		table(0x5e8170, uVar7 >> 8 & 0xff) ^
		table(0x5e8970, uVar9 >> 8 & 0xff) ^
		table(0x5e8d70, (uVar11 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x2d)
	uVar6 =
		table(0x5ea570, uVar5 >> 8 & 0xff) ^
		table(0x5ea170, uVar17 >> 0x18) ^
		table(0x5ea970, uVar15 & 0xff) ^
		table(0x5ead70, uVar8 & 0xff) ^
		stateWord(state, 0x30)
	uVar13 =
		table(0x5eb570, uVar15 >> 0x18) ^
		table(0x5eb170, uVar5 & 0xff) ^
		table(0x5eb970, uVar8 >> 0x18) ^
		table(0x5ebd70, (uVar17 >> 0xe & 0x3fc) / 4) ^
		stateWord(state, 0x31)
	uVar10 =
		table(0x5ef570, uVar13 & 0xff)
	uVar11 =
		table(0x5ef170, uVar13 >> 0x18)
	uVar7 =
		table(0x5ef970, uVar13 >> 8 & 0xff)
	uVar13 =
		table(0x5efd70, (uVar13 >> 0xe & 0x3fc) / 4)
	uVar16 =
		table(0x5ec570, (uVar8 >> 0xe & 0x3fc) / 4) ^
		table(0x5ec170, (uVar15 >> 0xe & 0x3fc) / 4) ^
		table(0x5ec970, uVar17 >> 8 & 0xff) ^
		table(0x5ecd70, uVar5 >> 0x18) ^
		stateWord(state, 0x32)
	uVar9 =
		table(0x5f0570, uVar16 & 0xff)
	uVar12 =
		table(0x5f0170, uVar16 >> 0x18)
	uVar14 =
		table(0x5f0970, uVar16 >> 8 & 0xff)
	uVar16 =
		table(0x5f0d70, (uVar16 >> 0xe & 0x3fc) / 4)
	uVar17 =
		table(0x5ed570, uVar17 & 0xff) ^
		table(0x5ed170, uVar8 >> 8 & 0xff) ^
		table(0x5ed970, (uVar5 >> 0xe & 0x3fc) / 4) ^
		table(0x5edd70, uVar15 >> 8 & 0xff) ^
		stateWord(state, 0x33)
	uVar5 =
		table(0x5f1570, uVar17 & 0xff)
	uVar8 =
		table(0x5f1170, uVar17 >> 0x18)
	uVar15 =
		table(0x5f1970, uVar17 >> 8 & 0xff)
	uVar17 =
		table(0x5f1d70, (uVar17 >> 0xe & 0x3fc) / 4)
	uVar1 = stateWord(state, 0x35)
	uVar2 = stateWord(state, 0x36)
	uVar3 = stateWord(state, 0x37)
	setWord(out, 0,
		table(0x5ee570, uVar6 >> 8 & 0xff) ^
		table(0x5ee170, uVar6 & 0xff) ^
		table(0x5ee970, (uVar6 >> 0xe & 0x3fc) / 4) ^
		table(0x5eed70, uVar6 >> 0x18) ^
		stateWord(state, 0x34))
	setWord(out, 1, uVar10 ^ uVar11 ^ uVar7 ^ uVar13 ^ uVar1)
	setWord(out, 2, uVar9 ^ uVar12 ^ uVar14 ^ uVar16 ^ uVar2)
	setWord(out, 3, uVar5 ^ uVar8 ^ uVar15 ^ uVar17 ^ uVar3)
}

func stateWord(state *[744]byte, index int) uint32 {
	return binary.LittleEndian.Uint32(state[index*4:])
}

func setWord(out *[16]byte, index int, value uint32) {
	binary.LittleEndian.PutUint32(out[index*4:], value)
}
