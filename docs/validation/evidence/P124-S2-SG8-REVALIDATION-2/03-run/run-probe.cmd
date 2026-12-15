@echo off
cd /d D:\LZProjects\prfrail
"D:\LZProjects\prfrail\tmp\P124-S2-SG8-REVALIDATION-2\03-run\prfrail-p124.exe" ai check --chain D:\LZProjects\prfrail\tmp\P124-S2-SG8-REVALIDATION-2\03-run\chain-host.json --channel agent-runner-cli --copilot "C:\Program Files\prfrail-copilot\copilot.exe" --max-requests 1 --out D:\LZProjects\prfrail\tmp\P124-S2-SG8-REVALIDATION-2\03-run\availability.json --workspace D:\LZProjects\prfrail\tmp\P124-S2-SG8-REVALIDATION-2\03-run\ws --json > "D:\LZProjects\prfrail\tmp\P124-S2-SG8-REVALIDATION-2\03-run\01-stdout.raw" 2> "D:\LZProjects\prfrail\tmp\P124-S2-SG8-REVALIDATION-2\03-run\02-stderr.raw"
exit /b %ERRORLEVEL%
