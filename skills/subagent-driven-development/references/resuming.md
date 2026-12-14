<document id="resuming" part-of="superpowers:subagent-driven-development">
  <context>Existing ledger at &lt;workspace&gt;/progress.md.</context>
  <case when="First line names your plan file">Treat tasks with "Task &lt;N&gt;: complete" as DONE. Do not re-dispatch them. Resume at the first task without that line. If a task's last line is a fix round, resume at the next round.</case>
  <case when="First line names another plan file, or ledger is at .bbq/sdd/progress.md">Leave it in place and start a fresh ledger for your plan.</case>
</document>
