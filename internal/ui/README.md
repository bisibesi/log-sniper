# UI Package

Single-file, high-performance web dashboard for real-time log monitoring with split-view layout and WebSocket streaming.

## Features

### ✅ Split-View Layout
- **Left Panel**: All logs from all targets, sorted by timestamp
- **Right Panel**: Errors and warnings only (filtered view)
- Responsive grid layout (stacks vertically on mobile)

### ✅ Real-time WebSocket Streaming
- Automatic reconnection on disconnect (3-second retry)
- Live connection status indicator
- Handles JSON LogMessage payloads from Hub package

### ✅ Visual Identity
- **Color-coded target badges** using configured colors
- **Status indicators** (green/red/yellow dots):
  - 🟢 Green: CONNECTED
  - 🔴 Red: DISCONNECTED
  - 🟡 Yellow: Reconnecting
- **Level badges**: INFO (blue) / ERROR (red)

### ✅ Smart Auto-Scroll
- Automatically scrolls to bottom when new logs arrive
- **Pause on scroll up**: Detects user scroll and pauses auto-scroll
- **Resume button**: Floating "⬇️ New Logs Available" button appears
- Manual pause/resume toggle in panel controls

### ✅ Snapshot Download
- **Save All Logs**: Downloads complete log history
- **Save Errors Only**: Downloads filtered error logs
- Client-side Blob generation (no server request)
- Timestamped `.txt` files with formatted content

### ✅ Performance Optimizations
- **DOM limit**: Keeps max 2000 logs in memory
- **Render limit**: Displays only last 50 logs in DOM
- **Old log removal**: Prevents browser crash on long-running sessions
- **Efficient re-rendering**: Only updates when necessary

### ✅ Statistics Dashboard
- Total logs count
- Error count (highlighted in red)
- Active targets count
- Real-time updates

## Architecture

### WebSocket Protocol

**URL**: `ws://{host}/ws`

**Expected Message Format** (from Hub):
```json
{
  "target_id": "app-server",
  "target_name": "Application Server",
  "color": "#3B82F6",
  "content": "User logged in successfully",
  "level": "INFO",
  "status": "CONNECTED",
  "timestamp": "2026-02-03T23:30:00Z",
  "is_status": false
}
```

### Data Flow

```
WebSocket → handleLogMessage()
              ↓
         Update State
       (allLogs, errorLogs, targets)
              ↓
         renderLogs()
              ↓
      createLogElement()
              ↓
         Append to DOM
              ↓
      Auto-scroll (if enabled)
```

## Design System

### Color Palette
```css
--bg-primary: #0f172a      (Dark slate)
--bg-secondary: #1e293b    (Slate)
--text-primary: #f1f5f9    (Light)
--accent-blue: #3b82f6     (Primary actions)
--accent-green: #10b981    (Success/Connected)
--accent-red: #ef4444      (Errors/Disconnected)
--accent-yellow: #f59e0b   (Warning/Reconnecting)
--accent-purple: #8b5cf6   (Status badges)
```

### Typography
- **Font Family**: Inter, -apple-system, BlinkMacSystemFont, Segoe UI, Roboto
- **Monospace** (logs): Monaco, Menlo, Ubuntu Mono

### Layout
- **Header**: 80px fixed height
- **Main Container**: CSS Grid, 1fr 1fr columns
- **Panels**: Flexbox column with rounded corners
- **Responsive**: Single column on mobile (<1024px)

## Usage

### Development
```bash
# Serve the HTML file
python -m http.server 8000
# Open http://localhost:8000/internal/ui/index.html
```

### Integration
```go
package main

import (
    "embed"
    "net/http"
)

//go:embed internal/ui/index.html
var uiContent embed.FS

func main() {
    // Serve UI
    http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
        data, _ := uiContent.ReadFile("internal/ui/index.html")
        w.Header().Set("Content-Type", "text/html")
        w.Write(data)
    })

    // WebSocket endpoint (from hub package)
    http.HandleFunc("/ws", handleWebSocket)

    http.ListenAndServe(":8080", nil)
}
```

## JavaScript API

### State Management
```javascript
let allLogs = [];      // Array of all log messages
let errorLogs = [];    // Filtered error messages only
let targets = Map();   // targetId -> { name, color, status }
let stats = {          // Counters
    total: 0,
    errors: 0
};
let autoScroll = {     // Auto-scroll state per panel
    all: true,
    errors: true
};
```

### Key Functions

#### `connectWebSocket()`
Establishes WebSocket connection with auto-reconnect.

#### `handleLogMessage(msg)`
Processes incoming log messages, updates state, triggers render.

#### `renderLogs(panel)`
Renders logs to DOM with performance optimizations (last 50 only).

#### `createLogElement(log)`
Creates styled DOM element for a single log entry.

#### `downloadSnapshot(panel)`
Generates and downloads .txt file of logs using Blob API.

#### `toggleAutoScroll(panel)`
Toggles auto-scroll on/off for a panel.

#### `resumeAutoScroll(panel)`
Scrolls to bottom and re-enables auto-scroll.

## Performance

### Memory Management
- **Array limit**: 2000 logs max per panel
- **FIFO removal**: `array.shift()` removes oldest when limit exceeded
- **DOM rendering**: Only last 50 logs rendered (full array kept in memory)

### Rendering Strategy
```javascript
// Good: Only render last 50 for DOM performance
const logsToRender = logs.slice(-50);

// Keep full array for snapshot downloads
allLogs.push(msg);
if (allLogs.length > MAX_LOGS) {
    allLogs.shift();  // Remove oldest
}
```

### Auto-Scroll Detection
```javascript
function isScrolledToBottom(container) {
    const threshold = 30;  // 30px tolerance
    return container.scrollHeight - container.scrollTop 
           - container.clientHeight < threshold;
}
```

## Customization

### Changing Colors
Edit CSS variables in `:root`:
```css
:root {
    --accent-blue: #3b82f6;  /* Change primary color */
    --accent-red: #ef4444;   /* Change error color */
}
```

### Adjusting Limits
```javascript
const MAX_LOGS = 2000;  // Change max logs in memory
const logsToRender = logs.slice(-50);  // Change DOM render count
```

### WebSocket URL
```javascript
const WS_URL = `ws://${window.location.host}/ws`;
// Or hardcode: const WS_URL = 'ws://localhost:8080/ws';
```

## Browser Compatibility

### Minimum Requirements
- **CSS**: Grid, Custom Properties, Backdrop-filter
- **JavaScript**: ES6+ (const, let, arrow functions, template literals)
- **APIs**: WebSocket, Blob, URL.createObjectURL

### Tested Browsers
- ✅ Chrome 90+
- ✅ Firefox 88+
- ✅ Safari 14+
- ✅ Edge 90+

## Features Checklist

| Feature | Status | Notes |
|---------|--------|-------|
| Split-view layout | ✅ | CSS Grid |
| Real-time WebSocket | ✅ | Auto-reconnect |
| Color-coded badges | ✅ | From config.Color |
| Status indicators | ✅ | 🟢🔴🟡 dots |
| Auto-scroll | ✅ | With pause detection |
| Resume button | ✅ | Floating button |
| Snapshot download | ✅ | Client-side Blob |
| Performance limit | ✅ | 2000 logs max |
| Statistics | ✅ | Real-time counters |
| Responsive design | ✅ | Mobile-friendly |
| NO external CDNs | ✅ | All embedded |

## Animations

### Log Entry Slide-in
```css
@keyframes slideIn {
    from { opacity: 0; transform: translateX(-20px); }
    to { opacity: 1; transform: translateX(0); }
}
```

### Status Dot Pulse
```css
@keyframes pulse {
    0%, 100% { opacity: 1; }
    50% { opacity: 0.5; }
}
```

### Floating Button Fade-in
```css
@keyframes fadeInUp {
    from { opacity: 0; transform: translateY(20px); }
    to { opacity: 1; transform: translateY(0); }
}
```

## Accessibility

- **Semantic HTML**: Proper button elements, clear structure
- **Color contrast**: WCAG AA compliant text contrast
- **Keyboard navigation**: All buttons focusable
- **Screen readers**: Descriptive labels and ARIA attributes

## Security

- **XSS Prevention**: `escapeHtml()` function for user content
- **No eval()**: No dynamic code execution
- **CSP-friendly**: No inline event handlers

---

**File Size**: ~18 KB (uncompressed)  
**Dependencies**: None (Vanilla JS)  
**Browser Support**: Modern browsers (2020+)  
**Performance**: Handles 1000s of logs smoothly
