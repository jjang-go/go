#include "textflag.h"

// Input length is 0..65536. SSE2 is baseline on amd64.
TEXT ·goPPSumBlock<ABIInternal>(SB), NOSPLIT, $0-32
	MOVQ AX, SI
	MOVQ BX, CX
	PXOR X0, X0
	PXOR X1, X1
	PXOR X2, X2
	CMPQ CX, $64
	JB tail
loop:
	MOVOU (SI), X3
	MOVOU 16(SI), X4
	MOVOU 32(SI), X5
	MOVOU 48(SI), X6
	PSADBW X0, X3
	PSADBW X0, X4
	PSADBW X0, X5
	PSADBW X0, X6
	PADDQ X3, X1
	PADDQ X4, X2
	PADDQ X5, X1
	PADDQ X6, X2
	ADDQ $64, SI
	SUBQ $64, CX
	CMPQ CX, $64
	JAE loop
tail:
	CMPQ CX, $16
	JB reduce
vector:
	MOVOU (SI), X3
	PSADBW X0, X3
	PADDQ X3, X1
	ADDQ $16, SI
	SUBQ $16, CX
	CMPQ CX, $16
	JAE vector
reduce:
	TESTQ $8, CX
	JE four
	MOVQ (SI), X3
	PSADBW X0, X3
	PADDQ X3, X1
	ADDQ $8, SI
four:
	TESTQ $4, CX
	JE fold
	MOVL (SI), X3
	PSADBW X0, X3
	PADDQ X3, X1
	ADDQ $4, SI
fold:
	PADDQ X2, X1
	MOVOU X1, X2
	PSRLDQ $8, X2
	PADDQ X2, X1
	MOVQ X1, AX
	ANDQ $3, CX
	JE done
scalar:
	MOVBLZX (SI), DX
	ADDQ DX, AX
	INCQ SI
	DECQ CX
	JNZ scalar
done:
	RET

// For width W and W <= len <= 2W, load exactly W bytes at each end.
// Mask away the overlapping prefix of the second load. The mask begins
// at 16 - (2W - len). Neither load crosses the bounds of the slice.
DATA sumMask<>+0(SB)/8, $0
DATA sumMask<>+8(SB)/8, $0
DATA sumMask<>+16(SB)/8, $0xffffffffffffffff
DATA sumMask<>+24(SB)/8, $0xffffffffffffffff
GLOBL sumMask<>(SB), RODATA|NOPTR, $32

// AX, BX, CX hold base, length and capacity. Preserve all three on
// the jump to the chunked implementation. This leaf uses baseline SSE2.
TEXT ·goPPByteSum<ABIInternal>(SB), NOSPLIT|NOFRAME, $0-32
	LEAQ sumMask<>(SB), DX
	PXOR X0, X0
	CMPQ BX, $16
	JAE wide
	CMPQ BX, $8
	JB small
	MOVQ (AX), X1
	MOVQ -8(AX)(BX*1), X2
	MOVQ (DX)(BX*1), X3
	PAND X3, X2
	PSADBW X0, X1
	PSADBW X0, X2
	PADDQ X2, X1
	MOVQ X1, AX
	RET
small:
	CMPQ BX, $4
	JB tiny
	MOVL (AX), R8
	MOVL -4(AX)(BX*1), R9
	MOVL 8(DX)(BX*1), CX
	ANDL CX, R9
	MOVL R8, R10
	ANDL $0x00ff00ff, R8
	SHRL $8, R10
	ANDL $0x00ff00ff, R10
	ADDL R10, R8
	MOVL R9, R11
	ANDL $0x00ff00ff, R9
	SHRL $8, R11
	ANDL $0x00ff00ff, R11
	ADDL R11, R9
	ADDL R9, R8
	MOVWQZX R8, AX
	SHRL $16, R8
	ADDL R8, AX
	RET
wide:
	CMPQ BX, $32
	JA large
	MOVOU (AX), X1
	MOVOU -16(AX)(BX*1), X2
	MOVOU -16(DX)(BX*1), X3
	PAND X3, X2
	PSADBW X0, X1
	PSADBW X0, X2
	PADDQ X2, X1
	MOVOU X1, X2
	PSRLDQ $8, X2
	PADDQ X2, X1
	MOVQ X1, AX
	RET
tiny:
	TESTQ BX, BX
	JE zero
	MOVBLZX (AX), DX
	CMPQ BX, $1
	JE one
	MOVBLZX 1(AX), CX
	ADDQ CX, DX
	CMPQ BX, $2
	JE one
	MOVBLZX 2(AX), CX
	ADDQ CX, DX
one:
	MOVQ DX, AX
	RET
zero:
	XORL AX, AX
	RET
large:
	CMPQ BX, $65536
	JA chunked
	JMP ·goPPSumBlock<ABIInternal>(SB)
chunked:
	JMP ·goPPLargeSum<ABIInternal>(SB)
