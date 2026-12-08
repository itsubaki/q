# Quantum circuits

The `function` package provides circuits built from the gates of `q.Q`.
This guide explains the controlled modular arithmetic in [modexp.go](modexp.go),
from addition to the modular exponentiation used in Shor's algorithm.

## Dependencies

`C` means controlled, and `Inv` means inverse. A controlled operation acts when
`control` is `|1>` and leaves the inputs unchanged when it is `|0>`. Controls
and valid register values may be in superposition. The circuits use quantum
gates without measuring the control or arithmetic registers.

The call tree below shows which functions call which dependencies. Gate methods
belong to `q.Q`. The classical helpers are in [math/number/mod.go](../math/number/mod.go),
and `Fredkin` is in [fredkin.go](fredkin.go).

```text
CModExp2
|-- number.ModExp2           classical multiplier a^(2^j) mod N
`-- CModMul
    |-- number.ModInverse   classical inverse a^-1 mod N
    |-- CModMulAdd
    |   |-- CCNOT
    |   `-- CModAdd
    |       |-- CAdd
    |       |   |-- CMAJ    -> CCNOT, CCCNOT
    |       |   `-- CUMA    -> CCNOT, CCCNOT
    |       |-- InvCAdd
    |       |   |-- InvCUMA -> CCNOT, CCCNOT
    |       |   `-- InvCMAJ -> CCNOT, CCCNOT
    |       |-- xor (local) -> X
    |       `-- X, CCNOT
    |-- Fredkin             -> CNOT, CCNOT
    `-- InvCModMulAdd
        `-- CModMulAdd      with coefficient (N-a) mod N
```

Read from the bottom up to follow how the arithmetic is built. The following
operations assume `control = |1>` and the preconditions of each function.

| Function | Operation |
| --- | --- |
| `CMAJ` | Compute the majority stage used to propagate a carry |
| `InvCMAJ` | Reverse `CMAJ` |
| `CUMA` | Restore carry propagation inputs and write a sum bit in the adder |
| `InvCUMA` | Reverse `CUMA` |
| `CAdd` | `b = (b+a+carry) mod 2^n` |
| `InvCAdd` | `b = (b-a-carry) mod 2^n` |
| `CModAdd` | `target = (target+a) mod N` |
| `CModMulAdd` | `target = (target+a*source) mod N` |
| `InvCModMulAdd` | `target = (target-a*source) mod N` |
| `CModMul` | `target = a*target mod N` |
| `CModExp2` | `target = a^(2^j)*target mod N` |

## Addition and subtraction

`CMAJ` is the controlled majority stage of a ripple-carry adder. On basis
inputs, it stores the majority of `a`, `b`, and `carry` in `a`, propagating
the carry to the next bit. `CUMA` is the controlled unmajority-and-add stage.
In the adder, it restores the bits used to propagate the carry and writes
the sum bit to `b`. `InvCMAJ` reverses `CMAJ`, while `InvCUMA` reverses `CUMA`.

`CAdd` runs `CMAJ` from the least significant bit to the most significant bit,
then `CUMA` in the opposite direction. It preserves `a` and the input `carry`.
Initialize `carry` to `|0>` for ordinary addition. Overflow wraps modulo `2^n`.
`InvCAdd` reverses the circuit with `InvCUMA` and `InvCMAJ` to perform subtraction.

For example, with four-bit registers and `carry = 0`, adding `a = 3` to
`b = 5` changes `b` to `8`, preserving `a = 3` and `carry = 0`.

## Modular addition

`CModAdd` adds a classical constant `a` to `target` modulo `N`. For an enabled
control and valid target value `y`, its reduction proceeds as follows.

1. Load `a` into `work` and add it to `target` using `CAdd`.
2. Change `work` to `N` and subtract it using `InvCAdd`.
3. Record underflow from the leading target bit and add `N` back if needed.
4. Temporarily subtract `a`, use the leading bit to clear `underflow`, then
   add `a` again and clear `work`.

After step 3, `target` already holds `(y+a) mod N`. Step 4 restores the
workspace while retaining that result. The leading target bit represents
underflow in the fixed-width subtraction and returns to zero at the end.
The local `xor` helper uses `X` gates to load and change classical constants
in `work`. The conditional steps use controlled gates and work coherently
on superpositions.

For `a = 2` and `N = 5`, the reduction behaves as follows. Negative intermediate
values are represented modulo `2^m` in the actual `m`-bit register.

| Operation | Starting with y = 1 | Starting with y = 4 |
| --- | --- | --- |
| Add `a` | 3 | 6 |
| Subtract `N` | -2 | 1 |
| Add `N` back on underflow | 3 | 1 |
| Restore workspace | 3 | 1 |

## Modular multiply-add

`CModMulAdd` visits `source` from its least significant bit. At bit `k`, it
conditionally adds `(a*2^k) mod N` using `CModAdd`. The auxiliary bit
`mulControl` temporarily holds `control AND source[k]` and is cleared after
each addition. The source register is preserved.

For example, `source = 5 = 101` in binary selects the coefficients `a` and
`4a`, adding `5a` to `target` modulo `N`.

`InvCModMulAdd` reuses `CModMulAdd` with `(N-a) mod N` to subtract `a*source`
modulo `N`, using the identity `-a = N-a mod N`.

## Multiplication and uncomputation

`CModMul` updates `target` in place. It first computes the classical modular
inverse `inv` of `a`, then uses a separate `product` register. For
`control = |1>`, the register values evolve as follows, modulo `N`.

| Operation | target | product |
| --- | --- | --- |
| Initial state | x | 0 |
| `CModMulAdd(a)` | x | a*x |
| `Fredkin` swaps | a*x | x |
| `InvCModMulAdd(inv)` | a*x | 0 |

The final subtraction clears `product` because `inv*(a*x) = x mod N`.
Restoring temporary registers this way is called uncomputation. For example,
with `a = 2`, `N = 5`, and `x = 4`, the inverse is `3` and the register pairs
evolve as `(4, 0) -> (4, 3) -> (3, 4) -> (3, 0)`.

Multiplication must be reversible on valid target values, which requires
`a` and `N` to be coprime. `CModMul` returns `ErrNotCoprime` before applying
gates if the inverse does not exist. Other input preconditions are documented
on the individual functions and are not checked at runtime.

## Modular exponentiation

`CModExp2` computes the classical multiplier `a^(2^j) mod N` with
`number.ModExp2` and passes it to `CModMul`. It handles one exponent bit.
To compute `a^r mod N`, initialize `target` to `1` and call `CModExp2` for each
exponent bit `r_j`, using that bit as control and `j` as its power index.
Since `r = sum(r_j*2^j)`, the enabled multipliers together give `a^r mod N`.

For example, `r = 5 = 101` in binary enables `j = 0` and `j = 2`, giving
`a^(2^0) * a^(2^2) = a^5` modulo `N`. Bit index `j = 0` denotes the least
significant exponent bit even though registers are stored most significant
bit first. A superposition of exponents produces the corresponding coherent
modular exponentiation used in Shor's algorithm.

## Registers and workspace

Arithmetic registers are ordered most significant bit first. For `CModMul`
and `CModExp2`, `target` has `n` bits, where `n >= bits.Len(uint(N))`. The
caller supplies the following distinct registers and auxiliary bits.

| Name | Qubits | Role |
| --- | --- | --- |
| `control` | 1 | Enable the operation |
| `target` | n | Input and result, both in `[0, N)` |
| `product` | n+1 | Temporary multiplication result |
| `work` | n+1 | Temporary classical constant `a` or `N` |
| `carry` | 1 | Carry used by the addition circuit |
| `underflow` | 1 | Temporary modular reduction decision |
| `mulControl` | 1 | Control AND the current source bit |

One multiplication or exponent-bit operation uses `3*n+6` qubits, including
its control. No qubits are allocated inside these circuits. `product`, `work`,
`carry`, `underflow`, and `mulControl` must start in the all-zero state. Under
each function's stated preconditions, they return to zero and can be reused.

`CModAdd` and `CModMulAdd` require an extra leading bit in their target
register for underflow detection. `CModMul` uses `product` in that role and
swaps `target` with `product[1:]`, leaving the leading bit untouched.

See the function comments in [modexp.go](modexp.go) for exact register lengths,
valid input ranges, and integer arithmetic requirements. The executable examples
in [modexp_test.go](modexp_test.go) show how to allocate the registers and call
each circuit.

## Comparison with an optimized factoring circuit

Craig Gidney's article
[Why haven't quantum computers factored 21 yet?](https://algassert.com/post/2500)
includes an optimized circuit for factoring 21 and its
[OpenQASM source](https://algassert.com/assets/2025-08-30-why-no-factor-21/factor21.qasm).
The modular exponentiation here performs the same mathematical operation on
valid inputs, but uses a different gate construction. With `N = 21`, `a = 2`,
and ten exponent bits, both use the conditional multipliers
`2, 4, 16, 4, 16, 4, 16, 4, 16, 4`.

The article uses a specialized multiplication circuit optimized for 21. It
also simplifies the first conditional multiplication by 2 to two CNOT gates
because the accumulator starts at 1. This implementation instead builds
each nonidentity multiplication from modular additions, conditional swaps,
and uncomputation with the modular inverse. It skips multiplication by 1,
but does not apply the article's first-multiplication shortcut or its
specialized multiplication-by-4 and multiplication-by-16 circuits.

This implementation is more general and less optimized. Both approaches
implement modular arithmetic using quantum gates. The article's optimizations
use known inputs and modular arithmetic properties without requiring the
factors or the order in advance.
Here, the same construction supports other moduli and coprime bases under
the documented preconditions. Computing the multiplier `a^(2^j) mod N` and
its modular inverse classically does not require knowing the factors or order
either; the multiplication of the quantum register is still performed by gates.
