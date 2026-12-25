// Dates are evidence, not proof that an application is currently open.
const months = ["jan|january|januari","feb|february|februari","mar|march|maret","apr|april",
  "may|mei","jun|june|juni","jul|july|juli","aug|august|agustus","sep|sept|september",
  "oct|october|oktober","nov|november","dec|december|desember"];
const month = "(?:" + months.join("|") + ")";
const calendar = "(?:\\d{4}-\\d{2}-\\d{2}|(?:" + month + "\\s+\\d{1,2}|\\d{1,2}\\s+" + month + ")(?:,?\\s+\\d{4})?)";
const marker = "(?:deadline|apply by|applications? (?:close|due)|closing|due|tenggat|batas akhir|pendaftaran ditutup)";
const pattern = new RegExp("\\b(?:" + marker + "(?: is| on| pada)?\\s*[:–-]?\\s*(" + calendar +
  ")|(" + calendar + ")\\s+(?:application )?deadline)\\b", "gi");

function parseDate(label) {
  let [year,m,d] = label.split("-").map(Number);
  if (!label.includes("-")) {
    const parts = label.toLowerCase().replace(",","").split(/\s+/);
    const name = parts.find(p => /^[a-z]/.test(p));
    m = months.findIndex(names => names.split("|").includes(name)) + 1;
    d = Number(parts[0] === name ? parts[1] : parts[0]);
    year = Number(parts[2]) || null;
  }
  if (!m || m>12 || !d || d>new Date(Date.UTC(year ?? 2000,m,0)).getUTCDate()) return null;
  return {label, month:m, date:d, day:year ? Date.UTC(year,m-1,d) : null};
}

export function deadlines(title) {
  return [...title.matchAll(pattern)].map(match => parseDate(match[1] || match[2])).filter(Boolean);
}

export function fundingDetails(title, now = new Date()) {
  const dates = deadlines(title);
  const today = Date.UTC(now.getUTCFullYear(),now.getUTCMonth(),now.getUTCDate());
  const timing = dates.map(({label,day}) => label + (day === null ? " (year unknown)" :
    day < today ? " (date passed)" : "")).join(" / ");
  const relative = /\b(?:\d+|one|two|three|four|five|six|seven) (?:days?|hours?|hari) (?:remain|left|lagi)\b/i.test(title);
  const status = timing ? "Reported deadline · " + timing :
    relative ? "Relative deadline · exact date unknown" :
    /\brolling\b/i.test(title) ? "Rolling applications mentioned" : "Deadline unknown";
  // Quote explicit scope only. Never infer eligibility from the reader's profile.
  const terms = title.match(/\b(?:eligible (?:[\w-]+ ){0,8}startups in|open to|for teams building|applicants (?:must|need)|(?:[\w-]+ ){0,4}founders may apply|for (?:a proof of concept|businesses operating)|khusus|terbuka untuk)\b.{0,210}?(?=\.(?!\d)|;|, (?:pointing to|and (?:lists|invites))|$)/i);
  const excerpt = terms?.[0].trim();
  return status + " · " + (excerpt && !(title.length >= 300 && title.endsWith(excerpt)) ?
    "Post excerpt · “" + excerpt + "”" : "Check eligibility in the source");
}
