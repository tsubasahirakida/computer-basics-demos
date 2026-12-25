type User = { id: string; name: string };

const cache = new Map<string, User>();

function getUser(id: string): User {
  const hit = cache.get(id);
  if (hit) return hit;
  const user = { id, name: `user-${id}` }; // 本来は DB などから読む
  cache.set(id, user); // 消す処理がないので、id の種類の数だけ増え続ける
  return user;
}

// 試すために 10 万件で止める
for (let i = 1; i <= 100_000; i++) {
  getUser(String(i));
  if (i % 25_000 === 0) console.log("件数:", cache.size);
}
