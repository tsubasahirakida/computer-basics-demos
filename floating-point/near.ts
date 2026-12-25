function near(a: number, b: number, rel = 1e-9, abs = 1e-12): boolean {
  const scale = Math.max(Math.abs(a), Math.abs(b));
  return Math.abs(a - b) <= Math.max(rel * scale, abs);
}

console.log(near(0.1 + 0.2, 0.3));
console.log(near(1000000.1 + 0.2, 1000000.3));
console.log(near(1, 1.001));
