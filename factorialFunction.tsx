function f(n: number): number {
  // faktorial n (n!)
  let faktorial = 1
  for (let i = 1; i <= n; i++) {
    faktorial = faktorial * i
  }

  // 2 pangkat n
  let duaPangkatN = 1
  for (let i = 1; i <= n; i++) {
    duaPangkatN = duaPangkatN * 2
  }

  // faktiroal dibagi 2 pangkat n
  let hasil = faktorial / duaPangkatN

  // dibulatkan ke atas
  return Math.ceil(hasil)
}

// contoh penggunaan
console.log(f(0)) // 1
console.log(f(1)) // 1
console.log(f(5)) // 4
console.log(f(6)) // 12
