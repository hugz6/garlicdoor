# GarlicDoor

A lightweight, customizable web portal built with Go. Configure your links, notes, and markdown content through a simple YAML file.
I made this little app to have a web portal to all my applications hosted on my homelab.
It's not meant for production or anything like that and the UI was made by LLMs (I'm not a UX/UI person).

_Name explanation: “Garlic Door” is a play on words. When you translate it literally into French, it becomes “porte ail” (which sounds like “portal” in English)._

## Features

- ✨ **Easy Configuration** - Define everything in `config.yaml`
- 🎨 **Dark/Light Mode** - Toggle between themes with automatic preference saving
- 📝 **Markdown Support** - Write rich content with full markdown support
- 🔗 **Link Cards** - Organize your favorite links beautifully
- 🖼️ **Logo Support** - Add your custom logo to the header
- 📱 **Responsive Design** - Works perfectly on desktop, tablet, and mobile
- 🚀 **Lightweight** - No database, no complex setup required

## Quick Start

### Prerequisites

- Go 1.16 or higher
- A web browser

### Installation

1. **Clone or download this repository**

2. **Install Go dependencies**

3. **Edit the config to your taste**

4. **Add a .env, you can use the .env-template**

5. **Run the server:**
```bash
go run main.go
```

6. **Open your browser:**
```
http://HOST:PORT/ (see .env)
```

## Configuration Guide

All portal content is configured through the `config.yaml` file. The file uses YAML syntax and consists of three main parts: header configuration and content sections.

### Header Configuration

```yaml
title: "My Portal"              # Main title displayed in the header
description: "Welcome message"   # Subtitle shown below the title
logo: "/static/logo.png"        # Path to your logo (optional, use "" for no logo)
```

**Logo specifications:**
- Recommended size: 60x60 pixels (or any square ratio)
- Supported formats: PNG, JPG, SVG, GIF
- Path must be relative to the `static/` directory
- Leave empty (`logo: ""`) if you don't want a logo

### Sections Configuration

Sections are defined under the `sections:` key. Each section can be one of three types: **links**, **text**, or **markdown**.

```yaml
sections:
  - title: "Section Title"
    type: "links|text|markdown"
    # ... type-specific configuration
```

---

## Section Types

### 1. Links Section (`type: "links"`)

Displays a responsive grid of clickable link cards. Perfect for bookmarks, tools, and frequently visited websites.

**Configuration:**

```yaml
- title: "Useful Links"
  type: "links"
  items:
    - name: "Google"
      url: "https://google.com"
      description: "Search engine"
    - name: "GitHub"
      url: "https://github.com"
      description: "Code hosting platform"
    - name: "Stack Overflow"
      url: "https://stackoverflow.com"
```

**Fields:**
- `title` (required) - Section heading
- `type` (required) - Must be `"links"`
- `items` (required) - List of link objects
  - `name` (required) - Link title/label
  - `url` (required) - Destination URL (must include `http://` or `https://`)
  - `description` (optional) - Short description shown on the card

**Example use cases:**
- Bookmarks collection
- Tool dashboard
- Resource directory
- Quick access links

---

### 2. Text Section (`type: "text"`)

Displays a simple text block with a colored left border. Use this for plain text notes, reminders, or simple messages.

**Configuration:**

```yaml
- title: "Quick Notes"
  type: "text"
  content: "This is a simple text block. Perfect for quick notes, reminders, or any plain text content you want to display."
```

**Fields:**
- `title` (required) - Section heading
- `type` (required) - Must be `"text"`
- `content` (required) - Plain text content (no formatting)

**Example use cases:**
- Quick reminders
- Status messages
- Simple announcements
- Contact information

---

### 3. Markdown Section (`type: "markdown"`)

Displays rich formatted content using Markdown syntax. This is the most powerful section type, supporting headers, lists, code blocks, links, and more.

**Configuration:**

```yaml
- title: "Documentation"
  type: "markdown"
  content: |
    ## Getting Started

    Welcome! Here's what you can do with **markdown**:

    ### Features
    - **Bold text** and *italic text*
    - [Clickable links](https://example.com)
    - `Inline code` snippets
    - Lists (ordered and unordered)
    - Task lists
    - Code blocks with syntax highlighting
    - Blockquotes
    - Tables
    - And more!

    ### Code Example
    ```go
    func main() {
        fmt.Println("Hello, World!")
    }
    ```

    ### Task List
    - [x] Setup portal
    - [x] Add markdown support
    - [ ] Deploy to production

    > **Tip:** Blockquotes are perfect for highlighting important information!
```

**Fields:**
- `title` (required) - Section heading
- `type` (required) - Must be `"markdown"`
- `content` (required) - Markdown formatted text
  - Use `|` after `content:` for multiline text
  - Indent each line consistently

**Supported Markdown Features:**

| Feature | Syntax | Example |
|---------|--------|---------|
| Headers | `# H1` to `###### H6` | `## My Header` |
| Bold | `**text**` | **bold text** |
| Italic | `*text*` | *italic text* |
| Links | `[text](url)` | `[Google](https://google.com)` |
| Inline code | `` `code` `` | `console.log()` |
| Code blocks | ` ```language ` | ` ```go ` |
| Lists | `- item` or `1. item` | Bullet or numbered |
| Task lists | `- [x]` or `- [ ]` | Checkboxes |
| Blockquotes | `> text` | Quoted text |
| Horizontal rule | `---` | Divider line |
| Tables | Pipe syntax | See markdown docs |

---

## Complete Configuration Example

Here's a full example showing all three section types:

```yaml
title: "Developer Dashboard"
description: "My personal development portal"
logo: "/static/logo.png"

sections:
  # Links section for quick access
  - title: "Development Tools"
    type: "links"
    items:
      - name: "GitHub"
        url: "https://github.com"
        description: "Source code repositories"
      - name: "VS Code Web"
        url: "https://vscode.dev"
        description: "Online code editor"
      - name: "Stack Overflow"
        url: "https://stackoverflow.com"
        description: "Programming Q&A"

  # Text section for simple notes
  - title: "Daily Reminder"
    type: "text"
    content: "Remember to commit your code before leaving today! Team meeting at 3 PM."

  # Markdown section for rich content
  - title: "Project Status"
    type: "markdown"
    content: |
      ## Current Sprint

      ### Completed ✅
      - [x] User authentication
      - [x] Database schema
      - [x] API endpoints

      ### In Progress 🚧
      - [ ] Frontend dashboard
      - [ ] Email notifications

      ### Code Snippet
      ```javascript
      const fetchData = async () => {
        const response = await fetch('/api/data');
        return response.json();
      };
      ```

      > **Note:** Deployment scheduled for Friday

  # Another links section
  - title: "Learning Resources"
    type: "links"
    items:
      - name: "Go Documentation"
        url: "https://golang.org/doc"
      - name: "MDN Web Docs"
        url: "https://developer.mozilla.org"
```
