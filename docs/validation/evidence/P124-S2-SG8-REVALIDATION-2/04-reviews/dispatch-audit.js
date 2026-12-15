'use strict';

// Mechanical dispatch audit: reads the session transcript JSONL and prints
// every runSubagent dispatch with the exact arguments.agentName and model.
// Used for the P124 report dispatch table and the step-10 stdout attachment.
const fs = require('fs');
const path = require('path');

const defaultTranscript = path.join(
  process.env.APPDATA || '',
  'Code', 'User', 'workspaceStorage',
  'cb55b20f0cd6f845c95f4538166cf997',
  'GitHub.copilot-chat', 'transcripts',
  '2a5bd4ac-3bf1-4671-bbe4-752642b995d6.jsonl'
);
const transcriptPath = process.argv[2] || process.env.P124_TRANSCRIPT || defaultTranscript;
if (!fs.existsSync(transcriptPath)) {
  console.error('TRANSCRIPT_NOT_FOUND=' + transcriptPath);
  process.exit(2);
}

const buf = fs.readFileSync(transcriptPath);
const lines = buf.toString('utf8').split('\n');
let offset = 0;
const offsets = [];
for (let i = 0; i < lines.length; i++) {
  offsets.push(offset);
  offset += Buffer.byteLength(lines[i], 'utf8') + 1; // +1 for LF (file uses LF)
}

const starts = new Map();
const completes = new Map();
const results = new Map();
let lastAssistant = null;
for (let i = 0; i < lines.length; i++) {
  const line = lines[i];
  if (!line) continue;
  let obj;
  try { obj = JSON.parse(line); } catch { continue; }
  if (obj.type === 'assistant.message') lastAssistant = obj;
  if (obj.type === 'tool.execution_start' && obj.data && obj.data.toolName === 'runSubagent') {
    starts.set(obj.data.toolCallId, {
      line: i + 1,
      byteOffset: offsets[i],
      timestamp: obj.timestamp,
      args: obj.data.arguments || {}
    });
  }
  if (obj.type === 'tool.execution_complete' && obj.data && starts.has(obj.data.toolCallId)) {
    completes.set(obj.data.toolCallId, {
      line: i + 1,
      byteOffset: offsets[i],
      timestamp: obj.timestamp,
      success: obj.data.success
    });
    if (lastAssistant && lastAssistant.data && lastAssistant.data.content) {
      results.set(obj.data.toolCallId, {
        line: i + 1,
        contentLen: lastAssistant.data.content.length,
        firstLine: lastAssistant.data.content.split('\n').find((s) => s.trim()) || ''
      });
    }
  }
}

const rows = [...starts.entries()]
  .sort((a, b) => a[1].line - b[1].line)
  .map(([id, s]) => {
    const c = completes.get(id);
    const r = results.get(id);
    const a = s.args;
    return {
      line: s.line,
      byteOffset: s.byteOffset,
      agentName: a.agentName || '',
      model: a.model || '',
      description: a.description || '',
      promptBytes: Buffer.byteLength(a.prompt || '', 'utf8'),
      success: c ? c.success : null,
      completeLine: c ? c.line : null,
      durationSeconds: c ? Math.round(((new Date(c.timestamp) - new Date(s.timestamp)) / 1000) * 10) / 10 : null,
      resultFirstLine: r ? r.firstLine : ''
    };
  });

const crypto = require('crypto');
console.log('TRANSCRIPT_SHA256=' + crypto.createHash('sha256').update(buf).digest('hex').toUpperCase());
console.log('TRANSCRIPT_LINES=' + lines.length);
console.log('RUN_SUBAGENT_COUNT=' + rows.length);
console.log('| # | transcript 偏移 | agentName | 限定名 (model) | description | 结论首行 | dur(s) |');
console.log('|---|---|---|---|---|---|---|');
rows.forEach((r, idx) => {
  console.log('| ' + (idx + 1) + ' | L' + r.line + '/b' + r.byteOffset + ' | ' + r.agentName + ' | ' + r.model + ' | ' + r.description + ' | ' + r.resultFirstLine.replace(/\|/g, '\\|').slice(0, 100) + ' | ' + r.durationSeconds + ' |');
});
