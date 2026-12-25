const max = 3;
const cache = new Map<number, string>();

function get(key: number): string {
  let value = cache.get(key);
  if (value !== undefined) {
    cache.delete(key); // 入れ直して、順番の最後（最近使った側）に移す
  } else {
    value = `page-${key}`; // 本来は時間のかかる読み込み
    if (cache.size === max) {
      cache.delete(cache.keys().next().value!); // 先頭が一番長く使っていないもの
    }
  }
  cache.set(key, value);
  return value;
}

for (const key of [1, 2, 3, 1, 4, 1, 2]) {
  get(key);
  console.log(key, [...cache.keys()].join(" "));
}
