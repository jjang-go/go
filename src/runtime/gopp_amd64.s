#include "textflag.h"

// Input length is 0..65536. SSE2 is baseline on amd64.
TEXT ·goPPSumBlock<ABIInternal>(SB), NOSPLIT, $0-24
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
