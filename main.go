package main

import (
    "encoding/json"
    "fmt"
    "math/big"
    "os"
)

// ShareInput represents a share in the new format
type ShareInput struct {
    Base  string `json:"base"`
    Value string `json:"value"`
}

// InputPayload is the expected JSON structure for the new format
type InputPayload struct {
    Keys struct {
        N int `json:"n"`
        K int `json:"k"`
    } `json:"keys"`
    // Use json.RawMessage to capture all other fields
    OtherShares map[string]json.RawMessage `json:"-"`
}

// Share is used for computation (decimal x, y)
type Share struct {
    X string
    Y string
}

// --------- Modular Arithmetic Helpers ---------

func ModInverse(a, mod *big.Int) *big.Int {
    return new(big.Int).ModInverse(a, mod)
}

func ModAdd(a, b, mod *big.Int) *big.Int {
    res := new(big.Int).Add(a, b)
    res.Mod(res, mod)
    return res
}

func ModSub(a, b, mod *big.Int) *big.Int {
    res := new(big.Int).Sub(a, b)
    res.Mod(res, mod)
    return res
}

func ModMul(a, b, mod *big.Int) *big.Int {
    res := new(big.Int).Mul(a, b)
    res.Mod(res, mod)
    return res
}

func ModPow(a, e, mod *big.Int) *big.Int {
    res := new(big.Int).Exp(a, e, mod)
    return res
}

// --------- Gaussian Elimination (mod prime) ---------

func GaussianElimination(A [][]*big.Int, b []*big.Int, mod *big.Int) []*big.Int {
    n := len(A)
    m := len(A[0])
    x := make([]*big.Int, m)

    for i := 0; i < m; i++ {
        inv := ModInverse(A[i][i], mod)
        for j := i; j < m; j++ {
            A[i][j] = ModMul(A[i][j], inv, mod)
        }
        b[i] = ModMul(b[i], inv, mod)

        for k := 0; k < n; k++ {
            if k != i {
                factor := A[k][i]
                for j := i; j < m; j++ {
                    temp := ModMul(factor, A[i][j], mod)
                    A[k][j] = ModSub(A[k][j], temp, mod)
                }
                temp := ModMul(factor, b[i], mod)
                b[k] = ModSub(b[k], temp, mod)
            }
        }
    }

    for i := 0; i < m; i++ {
        x[i] = new(big.Int).Mod(b[i], mod)
    }
    return x
}

// --------- Secret Recovery (Berlekamp–Welch) ---------

func RecoverConstant(n, k int, shares []Share, prime *big.Int) *big.Int {
    t := (n - k) / 2
    qDeg := k - 1
    eDeg := t

    numVars := qDeg + 1 + eDeg
    A := make([][]*big.Int, n)
    b := make([]*big.Int, n)

    for i, sh := range shares {
        xi := new(big.Int)
        yi := new(big.Int)
        xi.SetString(sh.X, 10)
        yi.SetString(sh.Y, 10)

        row := make([]*big.Int, numVars)
        // Q(x) terms
        for j := 0; j <= qDeg; j++ {
            exp := big.NewInt(int64(j))
            row[j] = ModPow(xi, exp, prime)
        }

        // E(x) terms
        for j := 1; j <= eDeg; j++ {
            exp := big.NewInt(int64(j))
            val := ModPow(xi, exp, prime)
            val = ModMul(val, yi, prime)
            row[qDeg+j] = new(big.Int).Neg(val)
            row[qDeg+j].Mod(row[qDeg+j], prime)
        }

        A[i] = row
        b[i] = new(big.Int).Mod(yi, prime)
    }

    solution := GaussianElimination(A, b, prime)
    return new(big.Int).Mod(solution[0], prime)
}

func main() {
    // Read JSON from stdin
    var inputMap map[string]json.RawMessage
    if err := json.NewDecoder(os.Stdin).Decode(&inputMap); err != nil {
        fmt.Println("Error reading input:", err)
        return
    }

    // Extract keys
    var keys struct {
        N int `json:"n"`
        K int `json:"k"`
    }
    if err := json.Unmarshal(inputMap["keys"], &keys); err != nil {
        fmt.Println("Error reading keys:", err)
        return
    }

    // Remove 'keys' from map to get only shares
    delete(inputMap, "keys")

    // Convert shares to []Share with decimal x, y
    shares := make([]Share, 0, len(inputMap))
    for k, v := range inputMap {
        var share ShareInput
        if err := json.Unmarshal(v, &share); err != nil {
            fmt.Println("Error reading share:", err)
            return
        }
        // Convert k (the x value) from string to int, then to decimal string
        x := new(big.Int)
        x.SetString(k, 10)
        // Convert share.Value from share.Base to decimal
        y := new(big.Int)
        base := 10
        fmt.Sscanf(share.Base, "%d", &base)
        y.SetString(share.Value, base)
        shares = append(shares, Share{
            X: x.String(),
            Y: y.String(),
        })
    }

    // Use a fixed prime as before
    primeStr := "208351617316091241234326746312124448251235562226470491514186331217050270460481"
    prime := new(big.Int)
    prime.SetString(primeStr, 10)

    n := keys.N
    kVal := keys.K
    secret := RecoverConstant(n, kVal, shares, prime)

    // Print result as JSON
    output := map[string]string{"secret": secret.String()}
    json.NewEncoder(os.Stdout).Encode(output)
}