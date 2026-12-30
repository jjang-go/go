# Go++ (`jjang-go/gopp`) 운영 원칙 및 개발 규칙

Go++는 공식 Go([golang/go](https://github.com/golang/go))를 포크하여 **Go의 핵심 철학을 깨지 않으면서 Rust·C++에 근접한 실행 성능**을 달성하는 프로젝트입니다.
이 문서는 업스트림 Go와의 충돌을 최소화하기 위해 루트 `README.md` 대신 별도 파일(`GOPP.md`)로 관리합니다.

---

## 1. Go++ 핵심 철학 (절대 깨지 않는 원칙)

1. **문법·예약어 100% 호환**: 기존 Go 예약어 25개, `.go` 소스, `go.mod`를 그대로 유지합니다. 새 키워드나 소유권 문법을 도입하지 않습니다.
2. **빠른 빌드 유지**: 동일 리비전 Stock Go 대비 **컴파일 시간 +10% 초과 증가 금지** (CI 자동 차단).
3. **GC · Goroutine 유지**: 기존 가비지 컬렉터와 고루틴·채널 동시성 모델을 제거하지 않습니다.
4. **메모리 안전성 & IEEE 754 정확도 보장**:
   - 일반 개발자는 `unsafe`나 특수 플래그 없이 기존 Go 코드 그대로 안전하게 사용합니다.
   - 모든 SIMD/겹쳐 읽기 최적화는 슬라이스 경계 `[0, len)` 밖을 1바이트도 읽지 않아야 하며, 앞·뒤 `PROT_NONE` 가드 페이지 테스트를 통과해야 합니다.
   - `-N` 디버그 빌드 및 `-race`/계측 빌드에서는 최적화를 비활성화하고 기본 Go 경로로 폴백합니다.
   - 부동소수점 최적화는 IEEE 754 연산 순서와 결과를 변경하지 않습니다(`-ffast-math` 금지).
5. **CPU 호환성 유지**: 기본 빌드 타깃(`GOAMD64=v1`) 호환성을 유지합니다. AVX2/FMA 등 최신 명령어는 런타임 CPUID 분기(`internal/cpu`)로만 활성화합니다.

---

## 2. 업스트림 Go 동기화 및 코드 격리 규칙

공식 Go(`upstream`, `https://github.com/golang/go.git`)가 새 버전을 릴리스할 때 충돌 없이 반영하기 위해 아래 규칙을 지킵니다.

### 코드 격리 원칙
- **신규 로직은 전용 파일로 분리**:
  - 컴파일러: `src/cmd/compile/internal/walk/unroll.go`, `src/cmd/compile/internal/ssacompile/loadforward.go` 등
  - 런타임: `src/runtime/gopp_*.{go,s}`
  - 벤치마크·게이트·도구: `misc/gopp/`
- **기존 Go 코어 파일에는 최소 훅(1~3줄)만 허용**:
  - 현재 코어 훅 위치: `walk/range.go`, `walk/stmt.go`, `ssacompile/compile.go`, `typecheck/builtin.go`, `typecheck/_builtin/runtime.go`

### 공식 Go 버전업 반영 절차
```bash
git fetch upstream --tags
git checkout -b chore/sync-go-<버전> develop
git merge <공식-Go-태그>   # 예: go1.28.0
# 충돌 해소 후 PR 오픈 → standard-suite, quality-safety, byte-sum CI 통과 확인 → develop 병합
```

---

## 3. Git Flow 및 필수 품질·성능 게이트

### 브랜치 전략
- `master`: 안정 릴리스 (직접 푸시·force-push·삭제 차단)
- `develop`: 개발 통합 (직접 푸시·force-push·삭제 차단, `standard-suite`·`quality-safety` 필수 통과)
- `feature/*`, `fix/*`, `chore/*`: `develop`에서 분기 → PR 검증 후 병합 (히스토리 유지 `--merge` 권장)
- `release/*`: `develop`에서 분기 → 최종 검증 후 `master` 및 `develop` 병합 + 태그 발행

### 3언어(Go++ · Rust · C++) 필수 비교 및 CI 게이트
모든 성능 작업은 반드시 **Go++ · Rust(`rustc -O`) · C++(`g++ -O3 -std=c++20`) + Stock Go** 를 동일 알고리즘·1 CPU 고정·균형 순서로 측정합니다.

| 워크플로 | 검증 내용 | 차단 기준 |
|---|---|---|
| `Go++ standard benchmarks` (`standard-suite`) | CLBG 4종(`nbody`, `binarytrees`, `spectralnorm`, `fannkuch`) + `jsonparse` 3언어 비교 | 체크섬 불일치 또는 Stock Go 대비 `> 1.05x` |
| `Go++ quality & safety gates` (`quality-safety`) | 가드 페이지 OOB(`PROT_NONE`, 일반+`-race`), 컴파일러·표준 라이브러리 15개 패키지, 컴파일 시간, Peak RSS, Heap Alloc, HTTP/JSON P99(3언어) | 테스트 실패, 컴파일 시간 `> 1.10x`, RSS/P99 `> 1.05x`, Mallocs 증가 |
| `Go++ byte-sum regression` (`byte-sum`) | `[]byte` 합산 1~32B·63/64/65B·4KiB·1MiB 3언어 + Previous Go++ 비교 | 체크섬 불일치 또는 기준선 대비 `> 1.05x` / `REVIEW` |

---

## 4. `gopp` CLI 빌드 및 설치

공식 `go` 명령어와 충돌 없이 `gopp` CLI로 사용할 수 있습니다. 내부 툴체인 호환성을 위해 `bin/go`는 그대로 유지하고 `bin/gopp`를 제공합니다.

```bash
# 저장소 루트에서 빌드 및 bin/gopp 생성 (선택적으로 ~/.local/bin/gopp 링크)
bash misc/gopp/install.sh

# 사용 예시
gopp version
gopp build ./...
gopp test ./...
```
