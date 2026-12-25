import { deadlines } from "./discovery-funding.js";

const day = 86400000;
const words = ["zero","one","two","three","four","five","six","seven","eight","nine","ten"];

// A native account path is stronger than a display name. Unsupported URL
// formats stay separate until their adapter provides a reliable account key.
function account(url) {
  try {
    const u = new URL(url);
    if (u.protocol !== "https:" || !/^(?:www\.)?(?:x|twitter)\.com$/.test(u.hostname)) return;
    const handle = u.pathname.match(/^\/([a-z0-9_]{1,15})\/status\/\d+\/?$/i)?.[1].toLowerCase();
    if (handle && handle !== "i") return handle;
  } catch { return; }
}

function signal(hit) {
  if (!["Application mentioned","Possible offer"].includes(hit.kind)) return;
  const owner = account(hit.url);
  const published = Date.parse(hit.publishedAt);
  if (!owner || !Number.isFinite(published) || !/\b(?:startups?|founders?)\b/i.test(hit.title)) return;
  const amounts = hit.title.match(/[$€£]\s*\d[\d,]*(?:\.\d+)?(?:\s*(?:million|billion|thousand|[kmb]))?\b/gi);
  if (amounts?.length !== 1) return;
  const dates = deadlines(hit.title);
  const relative = hit.title.match(/\b(\d{1,2}|one|two|three|four|five|six|seven|eight|nine|ten) days? (?:remain|left)\b/i);
  if (dates.length + Number(!!relative) !== 1) return;
  // Relative days are only a matching hint, never a confirmed cutoff.
  let date = dates[0];
  if (relative) {
    const days = Number(relative[1]) || words.indexOf(relative[1].toLowerCase());
    if (days < 1) return;
    const t = new Date(published + days * day);
    date = {month:t.getUTCMonth()+1, date:t.getUTCDate(), day:Math.floor(+t/day)*day};
  }
  const amount = amounts[0].replace(/\s/g,"").toLowerCase();
  const program = hit.title.match(/\b(?:[A-Z][\w-]+ ){1,3}(?:Fund|Program|Accelerator|Fellowship|Grant|Ventures)\b/)?.[0];
  if (/\b(?:cohort|batch|track|round|series)\s+[a-z0-9]+\b/i.test(hit.title)) return;
  return {owner, amount, published, date, program, relative:!!relative};
}

function compare(a,b) {
  if (!a || !b || a.owner !== b.owner || a.amount !== b.amount || a.program !== b.program ||
      Math.abs(a.published-b.published)>7*day || (a.relative && b.relative)) return;
  const x=a.date, y=b.date;
  return x.month===y.month && x.date===y.date && (x.day===null || y.day===null || x.day===y.day)
    ? "possible" : "conflict";
}

// Rebuild from the visible rows on every refinement. Never mutate source
// groups or pass a related post through to the provider implicitly.
export function opportunities(groups, query) {
  const entries = groups.map(([hit])=>({hit, related:[], conflicts:[]}));
  if (!query.startupFunding) return entries;
  const signals = entries.map(e=>signal(e.hit));
  const buckets = [];
  for (let i=0;i<entries.length;i++) {
    for (let j=0;j<i;j++) {
      if (compare(signals[i],signals[j])==="conflict") {
        entries[i].conflicts.push(entries[j].hit);
        entries[j].conflicts.push(entries[i].hit);
      }
    }
  }
  for (let i=0;i<entries.length;i++) {
    const bucket = signals[i] && !entries[i].conflicts.length &&
      buckets.find(ids=>ids.every(j=>!entries[j].conflicts.length && compare(signals[i],signals[j])==="possible"));
    if (bucket) bucket.push(i);
    else buckets.push([i]);
  }
  return buckets.map(ids=>{
    const seed = ids.find(i=>entries[i].hit.ref.kind==="timeline" &&
      query.seeds.some(s=>s.id===entries[i].hit.ref.id));
    const main = entries[seed ?? ids[0]];
    main.related = ids.filter(i=>entries[i]!==main).map(i=>entries[i].hit);
    return main;
  });
}
