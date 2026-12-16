// Runs the whole UI suite once for each SauceDemo user, then builds the summary table.
const { spawnSync } = require('child_process');
for (const u of ['standard_user', 'problem_user', 'error_user']) {
  console.log(`\n===== Running UI tests as ${u} =====`);
  spawnSync('npx', ['playwright', 'test'], { stdio: 'inherit', shell: true, env: { ...process.env, SAUCE_USER: u } });
}
spawnSync('node', ['summarize.js'], { stdio: 'inherit', shell: true });
