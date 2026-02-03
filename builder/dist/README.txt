Log Sniper - Real-time Log Monitor
===================================

Version: 1.0.0
Build Date: 2026-02-04
Platform: Multi-platform (Windows/Linux)

Quick Start
-----------

1. Copy config.yaml to the same directory as the executable
2. Edit config.yaml with your log targets
3. Run the executable:
   
   Windows:
   > logsniper-windows-amd64.exe

   Linux:
   $ ./logsniper-linux-amd64

4. Open your browser to http://localhost:8080

Configuration
-------------

Edit config.yaml to configure:
- Server port (default: 8080)
- Log targets (local files or SSH connections)
- Error keywords for detection
- Slack webhook for alerts (optional)

Example config.yaml:
--------------------

server:
  port: 8080

targets:
  - name: "Application Log"
    type: local
    path: "/var/log/app.log"
    encoding: utf-8
    color: "#3B82F6"

  - name: "Remote Server"
    type: ssh
    path: "/var/log/syslog"
    encoding: utf-8
    color: "#10B981"
    ssh:
      host: "server.example.com:22"
      user: "admin"
      privateKeyPath: "/path/to/key"

alert:
  enabled: false
  webhookURL: ""

error_keywords:
  - error
  - fatal
  - exception

Features
--------

✅ Real-time log streaming
✅ WebSocket-based live updates
✅ Split-view dashboard (All logs / Errors only)
✅ Color-coded log sources
✅ Auto-reconnecting SSH connections
✅ Auto-encoding detection (UTF-8/EUC-KR)
✅ Slack alerting with throttling
✅ Snapshot download (save logs as .txt)
✅ Performance optimized (max 2000 logs)

Troubleshooting
---------------

Q: Port 8080 already in use
A: Change server.port in config.yaml

Q: SSH connection fails
A: Check SSH credentials and host:port format

Q: Logs not appearing
A: Check file path and permissions

Q: High memory usage
A: Increase max log limit or reduce targets

Support
-------

Documentation: README.md in project repository
License: MIT
Author: Senior Go Tech Lead
Created: 2026-02-03

---

Built with ❤️ using Go
