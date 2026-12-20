// What the phone keeps, in IndexedDB: the judge state (waiting taps, outbox, clock gap), the sign-in, the last
// contest data and the language. Each save resolves only once its transaction is complete.

const kvStore = "kv";

export async function openStore(name = "puzzle-judge") {
  const db = await request(Object.assign(indexedDB.open(name, 1), {
    onupgradeneeded: event => event.target.result.createObjectStore(kvStore),
  }));

  function put(entries) {
    return new Promise((resolve, reject) => {
      // Strict: the judge is told an action is recorded only once it is on the phone's disk.
      const tx = db.transaction(kvStore, "readwrite", { durability: "strict" });
      const kv = tx.objectStore(kvStore);
      for (const [key, value] of Object.entries(entries)) kv.put(value, key);
      tx.oncomplete = () => resolve();
      tx.onerror = () => reject(tx.error);
      tx.onabort = () => reject(tx.error ?? new Error("transaction aborted"));
    });
  }

  async function load() {
    const kv = db.transaction(kvStore).objectStore(kvStore);
    const [judge, signIn, contest, lang] = await Promise.all(
      ["judge", "signIn", "contest", "lang"].map(key => request(kv.get(key))));
    return { judge: judge ?? {}, signIn: signIn ?? null, contest: contest ?? null, lang: lang ?? null };
  }

  return {
    load,
    saveJudge: judge => put({ judge }),
    saveSignIn: signIn => put({ signIn }),
    saveContest: contest => put({ contest }),
    saveLang: lang => put({ lang }),
  };
}

function request(req) {
  return new Promise((resolve, reject) => {
    req.onsuccess = () => resolve(req.result);
    req.onerror = () => reject(req.error);
  });
}
