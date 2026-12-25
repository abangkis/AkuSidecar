const stop = new Set("what can i learn about this post and the related posts my which could apply for to are from who how would should where with program programs yang dan apa saya dari untuk mana apakah ini bisa".split(" "));

export function searchTerms(prompt) {
  const terms = Array.from(new Set((prompt.toLowerCase().match(/[\p{L}\p{N}]+/gu) || [])
    .filter(word => word.length > 1 && !stop.has(word))));
  if (terms.some(t => /^(funding|grants?|pendanaan|hibah)$/.test(t))) {
    return ["startup funding", "grant", /hibah|pendanaan/i.test(prompt) ? "pendanaan" : "equity-free"];
  }
  return [...new Set([terms.slice(0, 3).join(" "), ...terms.slice(0, 2)].filter(Boolean)
    .map(q => q.slice(0, 180)))];
}

export function localQuery(prompt, posts, allowed) {
  return { queries: searchTerms(prompt), sources: allowed, seeds: posts.map(post => ({kind:"timeline", id:post.id})) };
}
