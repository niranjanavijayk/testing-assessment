// Reads reports/<user>-results.json and writes ../evidence/reports/ui-results.md (pass/fail matrix)
const fs = require('fs');
const users = ['standard_user', 'problem_user', 'error_user'];
const rows = {};
function walk(suite, user) {
  for (const s of suite.specs || []) {
    const id = (s.title.match(/UI-\d+/) || [s.title])[0];
    rows[id] = rows[id] || { title: s.title.replace(/^UI-\d+\s*/, '') };
    rows[id][user] = s.ok ? '✅ PASS' : '❌ FAIL';
  }
  for (const c of suite.suites || []) walk(c, user);
}
for (const u of users) {
  const f = `reports/${u}-results.json`;
  if (!fs.existsSync(f)) { console.log('missing', f); continue; }
  walk({ suites: JSON.parse(fs.readFileSync(f, 'utf8')).suites }, u);
}
let md = `# UI Test Results (Playwright)\n\nRun at: ${new Date().toISOString()}\n\n| ID | Test | standard_user | problem_user | error_user |\n|---|---|---|---|---|\n`;
for (const id of Object.keys(rows).sort()) {
  const r = rows[id];
  md += `| ${id} | ${r.title} | ${r.standard_user || '-'} | ${r.problem_user || '-'} | ${r.error_user || '-'} |\n`;
}
md += `\nA ❌ for problem_user / error_user is a bug found (those users contain bugs on purpose). A ❌ for standard_user would be a real defect or a flaky test.\n`;
fs.mkdirSync('../evidence/reports', { recursive: true });
fs.writeFileSync('../evidence/reports/ui-results.md', md);
console.log(md);
