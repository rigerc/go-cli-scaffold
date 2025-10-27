# Lip Gloss

Lip Gloss is a Go library for styling terminal layouts with an expressive, CSS-like API. It provides style definitions for building beautiful terminal user interfaces (TUIs) with support for colors, borders, alignment, padding, margins, and more.

## Overview

Lip Gloss automatically detects terminal capabilities and degrades colors appropriately for different color profiles. Users familiar with CSS will feel at home with Lip Gloss's declarative approach to terminal rendering. The library handles ANSI escape sequences, text alignment, wrapping, and complex layout operations while providing a simple chainable API.

## Installation

```bash
go get github.com/charmbracelet/lipgloss
```

## Basic Usage

### Creating and Rendering Styled Text

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
)

func main() {
    // Create a style with various properties
    style := lipgloss.NewStyle().
        Bold(true).
        Foreground(lipgloss.Color("#FAFAFA")).
        Background(lipgloss.Color("#7D56F4")).
        PaddingTop(2).
        PaddingLeft(4).
        Width(22)

    // Render text with the style
    output := style.Render("Hello, kitty")
    fmt.Println(output)

    // You can also set a string value on the style
    styledString := lipgloss.NewStyle().
        SetString("你好，猫咪。").
        Bold(true)
    fmt.Println(styledString) // Uses Stringer interface
}
```

## Colors

### Using Color Types

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
)

func main() {
    // ANSI 16 colors (4-bit)
    style1 := lipgloss.NewStyle().Foreground(lipgloss.Color("5")) // magenta

    // ANSI 256 colors (8-bit)
    style2 := lipgloss.NewStyle().Foreground(lipgloss.Color("201")) // hot pink

    // True Color (24-bit)
    style3 := lipgloss.NewStyle().
        Foreground(lipgloss.Color("#0000FF")).
        Background(lipgloss.Color("#FAFAFA"))

    // Adaptive colors - automatically chooses based on terminal background
    adaptiveStyle := lipgloss.NewStyle().
        Foreground(lipgloss.AdaptiveColor{Light: "236", Dark: "248"})

    // Complete colors with exact values per profile
    completeStyle := lipgloss.NewStyle().
        Foreground(lipgloss.CompleteColor{
            TrueColor: "#0000FF",
            ANSI256:   "86",
            ANSI:      "5",
        })

    // Complete adaptive colors
    complexStyle := lipgloss.NewStyle().
        Background(lipgloss.CompleteAdaptiveColor{
            Light: lipgloss.CompleteColor{TrueColor: "#d7ffae", ANSI256: "193", ANSI: "11"},
            Dark:  lipgloss.CompleteColor{TrueColor: "#d75fee", ANSI256: "163", ANSI: "5"},
        })

    fmt.Println(style1.Render("16 colors"))
    fmt.Println(style2.Render("256 colors"))
    fmt.Println(style3.Render("True color"))
    fmt.Println(adaptiveStyle.Render("Adaptive"))
    fmt.Println(completeStyle.Render("Complete"))
    fmt.Println(complexStyle.Render("Complex"))
}
```

## Text Formatting and Layout

### Text Formatting and Block Layout

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
)

func main() {
    // Inline text formatting
    inlineStyle := lipgloss.NewStyle().
        Bold(true).
        Italic(true).
        Underline(true).
        Strikethrough(true).
        Blink(true).
        Faint(true)

    // Block-level formatting with padding
    paddedStyle := lipgloss.NewStyle().
        Padding(1, 4, 2) // top, sides, bottom
        // Or use individual padding:
        // PaddingTop(1).PaddingRight(4).PaddingBottom(2).PaddingLeft(4)

    // Margins with shorthand
    marginStyle := lipgloss.NewStyle().
        Margin(2, 4) // vertical, horizontal

    // Text alignment
    leftAligned := lipgloss.NewStyle().
        Width(40).
        Align(lipgloss.Left)

    centerAligned := lipgloss.NewStyle().
        Width(40).
        Align(lipgloss.Center)

    rightAligned := lipgloss.NewStyle().
        Width(40).
        Align(lipgloss.Right)

    // Width and height constraints
    constrainedStyle := lipgloss.NewStyle().
        Width(24).
        Height(10).
        Foreground(lipgloss.Color("63"))

    text := "This is a longer piece of text that will be wrapped and aligned according to the style properties."

    fmt.Println(inlineStyle.Render("Formatted text"))
    fmt.Println(paddedStyle.Render("Padded"))
    fmt.Println(marginStyle.Render("With margins"))
    fmt.Println(leftAligned.Render(text))
    fmt.Println(centerAligned.Render(text))
    fmt.Println(rightAligned.Render(text))
    fmt.Println(constrainedStyle.Render(text))
}
```

## Borders

### Adding Borders

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
)

func main() {
    // Normal rectangular border
    normalBorder := lipgloss.NewStyle().
        BorderStyle(lipgloss.NormalBorder()).
        BorderForeground(lipgloss.Color("63")).
        Padding(1, 2)

    // Rounded border with selective edges
    roundedBorder := lipgloss.NewStyle().
        BorderStyle(lipgloss.RoundedBorder()).
        BorderForeground(lipgloss.Color("228")).
        BorderBackground(lipgloss.Color("63")).
        BorderTop(true).
        BorderLeft(true).
        Padding(1, 2)

    // Custom border
    customBorder := lipgloss.Border{
        Top:         "._.:*:",
        Bottom:      "._.:*:",
        Left:        "|*",
        Right:       "|*",
        TopLeft:     "*",
        TopRight:    "*",
        BottomLeft:  "*",
        BottomRight: "*",
    }

    customStyle := lipgloss.NewStyle().
        BorderStyle(customBorder).
        BorderForeground(lipgloss.Color("205")).
        Padding(1, 2)

    // Border shorthand - top and bottom only
    horizontalBorder := lipgloss.NewStyle().
        Border(lipgloss.ThickBorder(), true, false)

    // Double border on top and left (clockwise from top)
    partialBorder := lipgloss.NewStyle().
        Border(lipgloss.DoubleBorder(), true, false, false, true).
        Padding(1, 2)

    fmt.Println(normalBorder.Render("Normal border"))
    fmt.Println(roundedBorder.Render("Rounded border"))
    fmt.Println(customStyle.Render("Custom border"))
    fmt.Println(horizontalBorder.Render("Top/bottom border"))
    fmt.Println(partialBorder.Render("Partial border"))
}
```

## Style Inheritance and Composition

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
)

func main() {
    // Base style
    baseStyle := lipgloss.NewStyle().
        Foreground(lipgloss.Color("229")).
        Background(lipgloss.Color("63")).
        Padding(1, 2)

    // Simple copy via assignment
    copiedStyle := baseStyle
    modifiedCopy := copiedStyle.Bold(true) // Creates new copy with bold added

    // Inheritance - only unset rules are inherited
    childStyle := lipgloss.NewStyle().
        Foreground(lipgloss.Color("201")). // This won't be overridden
        Inherit(baseStyle)                  // Background and padding inherited

    // Unsetting rules
    unstyledStyle := lipgloss.NewStyle().
        Bold(true).
        UnsetBold().                       // Remove bold
        Background(lipgloss.Color("227")). // Yellow
        UnsetBackground()                  // Remove background

    // Transform function
    transformStyle := lipgloss.NewStyle().
        Transform(func(s string) string {
            return ">> " + s + " <<"
        })

    fmt.Println(baseStyle.Render("Base"))
    fmt.Println(copiedStyle.Render("Copy"))
    fmt.Println(modifiedCopy.Render("Modified copy"))
    fmt.Println(childStyle.Render("Child style"))
    fmt.Println(unstyledStyle.Render("Unset rules"))
    fmt.Println(transformStyle.Render("Transformed"))
}
```

## Layout Utilities

### Joining Text Blocks

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
)

func main() {
    // Create some styled blocks
    block1 := lipgloss.NewStyle().
        Background(lipgloss.Color("63")).
        Padding(1, 2).
        Render("Block 1\nLine 2\nLine 3")

    block2 := lipgloss.NewStyle().
        Background(lipgloss.Color("86")).
        Padding(1, 2).
        Render("Block 2\nLine 2\nLine 3\nLine 4\nLine 5")

    block3 := lipgloss.NewStyle().
        Background(lipgloss.Color("201")).
        Padding(1, 2).
        Render("Block 3\nLine 2")

    // Join horizontally along bottom edge
    horizontal := lipgloss.JoinHorizontal(
        lipgloss.Bottom,
        block1, block2, block3,
    )

    // Join horizontally with custom alignment (20% from top)
    horizontalCustom := lipgloss.JoinHorizontal(
        0.2,
        block1, block2, block3,
    )

    // Join vertically along center
    vertical := lipgloss.JoinVertical(
        lipgloss.Center,
        block1, block2, block3,
    )

    // Join vertically on right edge
    verticalRight := lipgloss.JoinVertical(
        lipgloss.Right,
        block1, block2, block3,
    )

    fmt.Println(horizontal)
    fmt.Println("\n" + horizontalCustom)
    fmt.Println("\n" + vertical)
    fmt.Println("\n" + verticalRight)
}
```

### Placing Text in Whitespace

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
)

func main() {
    styledText := lipgloss.NewStyle().
        Background(lipgloss.Color("63")).
        Foreground(lipgloss.Color("230")).
        Padding(1, 2).
        Render("Content")

    // Center horizontally in 80-cell space
    horizontal := lipgloss.PlaceHorizontal(80, lipgloss.Center, styledText)

    // Place at bottom of 30-line tall space
    vertical := lipgloss.PlaceVertical(30, lipgloss.Bottom, styledText)

    // Place in bottom-right corner of 30x80 space
    corner := lipgloss.Place(
        80, 30,
        lipgloss.Right, lipgloss.Bottom,
        styledText,
    )

    // With styled whitespace
    styledWhitespace := lipgloss.Place(
        80, 20,
        lipgloss.Center, lipgloss.Center,
        styledText,
        lipgloss.WithWhitespaceBackground(lipgloss.Color("236")),
        lipgloss.WithWhitespaceChars("."),
    )

    // Measure dimensions
    width := lipgloss.Width(styledText)
    height := lipgloss.Height(styledText)
    w, h := lipgloss.Size(styledText)

    fmt.Println(horizontal)
    fmt.Println(vertical)
    fmt.Println(corner)
    fmt.Println(styledWhitespace)
    fmt.Printf("Dimensions: %dx%d (also %dx%d)\n", width, height, w, h)
}
```

## Custom Renderers

### Custom Renderers for SSH/Multi-Client

```go
package main

import (
    "fmt"
    "os"
    "github.com/charmbracelet/lipgloss"
)

func main() {
    // Default renderer (uses stdout)
    defaultRenderer := lipgloss.DefaultRenderer()

    // Custom renderer for specific writer
    customRenderer := lipgloss.NewRenderer(os.Stdout)

    // Create styles on custom renderer
    style := customRenderer.NewStyle().
        Background(lipgloss.AdaptiveColor{Light: "63", Dark: "228"}).
        Foreground(lipgloss.AdaptiveColor{Light: "230", Dark: "16"}).
        Padding(1, 2)

    // The color profile and dark background are auto-detected per renderer
    rendered := style.Render("Custom renderer output")

    // Set explicit color profile (useful for testing)
    testRenderer := lipgloss.NewRenderer(os.Stdout)
    testRenderer.SetColorProfile(lipgloss.ColorProfile())
    testRenderer.SetHasDarkBackground(true)

    testStyle := testRenderer.NewStyle().
        Foreground(lipgloss.Color("201"))

    fmt.Println(rendered)
    fmt.Println(testStyle.Render("Test output"))

    // Check renderer properties
    fmt.Printf("Has dark background: %v\n", customRenderer.HasDarkBackground())
    fmt.Printf("Color profile: %v\n", customRenderer.ColorProfile())
}
```

## Specialized Components

### Table Rendering

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
    "github.com/charmbracelet/lipgloss/table"
)

func main() {
    // Define table data
    rows := [][]string{
        {"Chinese", "您好", "你好"},
        {"Japanese", "こんにちは", "やあ"},
        {"Arabic", "أهلين", "أهلا"},
        {"Russian", "Здравствуйте", "Привет"},
        {"Spanish", "Hola", "¿Qué tal?"},
    }

    // Define styles
    purple := lipgloss.Color("99")
    gray := lipgloss.Color("245")
    lightGray := lipgloss.Color("241")

    headerStyle := lipgloss.NewStyle().
        Foreground(purple).
        Bold(true).
        Align(lipgloss.Center)

    cellStyle := lipgloss.NewStyle().Padding(0, 1).Width(14)
    oddRowStyle := cellStyle.Foreground(gray)
    evenRowStyle := cellStyle.Foreground(lightGray)

    // Create table with dynamic styling
    t := table.New().
        Border(lipgloss.NormalBorder()).
        BorderStyle(lipgloss.NewStyle().Foreground(purple)).
        StyleFunc(func(row, col int) lipgloss.Style {
            switch {
            case row == table.HeaderRow:
                return headerStyle
            case row%2 == 0:
                return evenRowStyle
            default:
                return oddRowStyle
            }
        }).
        Headers("LANGUAGE", "FORMAL", "INFORMAL").
        Rows(rows...)

    // Add individual row
    t.Row("English", "You look absolutely fabulous.", "How's it going?")

    // Table with width constraints
    wideTable := table.New().
        Border(lipgloss.RoundedBorder()).
        BorderStyle(lipgloss.NewStyle().Foreground(lipgloss.Color("99"))).
        Headers("ID", "Name", "Email", "Status").
        Row("1", "Alice", "alice@example.com", "Active").
        Row("2", "Bob", "bob@example.com", "Inactive").
        Width(80)

    // Markdown-style table
    markdownTable := table.New().
        Border(lipgloss.MarkdownBorder()).
        BorderTop(false).
        BorderBottom(false).
        Headers("Column 1", "Column 2", "Column 3").
        Rows(rows[:3]...)

    fmt.Println(t)
    fmt.Println("\n" + wideTable.String())
    fmt.Println("\n" + markdownTable.Render())
}
```

### List Rendering

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
    "github.com/charmbracelet/lipgloss/list"
)

func main() {
    // Simple list with default bullet enumerator
    simpleList := list.New("A", "B", "C")
    fmt.Println(simpleList)

    // Nested list
    nestedList := list.New(
        "Produce",
        list.New("Apples", "Bananas", "Carrots"),
        "Dairy",
        list.New("Milk", "Cheese", "Yogurt"),
        "Bakery",
        list.New("Bread", "Croissants", "Muffins"),
    )

    // Styled list with Roman numerals
    enumeratorStyle := lipgloss.NewStyle().
        Foreground(lipgloss.Color("99")).
        MarginRight(1)

    itemStyle := lipgloss.NewStyle().
        Foreground(lipgloss.Color("212"))

    styledList := list.New(
        "Glossier",
        "Claire's Boutique",
        "Nyx",
        "Mac",
        "Milk",
    ).
        Enumerator(list.Roman).
        EnumeratorStyle(enumeratorStyle).
        ItemStyle(itemStyle)

    // Custom enumerator function
    duckGooseList := list.New("Duck", "Duck", "Duck", "Goose", "Duck")

    duckGooseList.Enumerator(func(items list.Items, i int) string {
        if items.At(i).Value() == "Goose" {
            return "Honk → "
        }
        return "Quack → "
    })

    // List with conditional styling
    selectedIdx := 2
    interactiveList := list.New("Option 1", "Option 2", "Option 3", "Option 4").
        ItemStyleFunc(func(items list.Items, i int) lipgloss.Style {
            if i == selectedIdx {
                return lipgloss.NewStyle().Foreground(lipgloss.Color("201")).Bold(true)
            }
            return lipgloss.NewStyle().Foreground(lipgloss.Color("240"))
        })

    fmt.Println("\nNested list:")
    fmt.Println(nestedList)
    fmt.Println("\nStyled list:")
    fmt.Println(styledList)
    fmt.Println("\nCustom enumerator:")
    fmt.Println(duckGooseList)
    fmt.Println("\nInteractive list:")
    fmt.Println(interactiveList)
}
```

### Tree Rendering

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/lipgloss"
    "github.com/charmbracelet/lipgloss/tree"
)

func main() {
    // Simple tree
    simpleTree := tree.Root(".").
        Child("A", "B", "C")

    // Nested tree structure
    fileTree := tree.Root(".").
        Child("README.md").
        Child(
            tree.Root("src").
                Child("main.go", "utils.go"),
        ).
        Child(
            tree.Root("tests").
                Child("main_test.go", "utils_test.go"),
        ).
        Child("go.mod", "go.sum")

    // Styled tree with rounded enumerator
    enumeratorStyle := lipgloss.NewStyle().
        Foreground(lipgloss.Color("63")).
        MarginRight(1)

    rootStyle := lipgloss.NewStyle().
        Foreground(lipgloss.Color("35")).
        Bold(true)

    itemStyle := lipgloss.NewStyle().
        Foreground(lipgloss.Color("212"))

    styledTree := tree.Root("⁜ Project").
        Child(
            "Config",
            tree.New().Child("settings.json", "credentials.json"),
            "Source",
            tree.New().Child("main.go", "handlers.go", "models.go"),
            "Tests",
            tree.New().Child("main_test.go", "integration_test.go"),
        ).
        Enumerator(tree.RoundedEnumerator).
        EnumeratorStyle(enumeratorStyle).
        RootStyle(rootStyle).
        ItemStyle(itemStyle)

    // Custom indenter
    customTree := tree.Root("Root").
        Child("Item 1", "Item 2", "Item 3").
        Indenter(func(children tree.Children, index int) string {
            if index == children.Length()-1 {
                return "  "
            }
            return "│ "
        })

    // Tree with conditional styling
    selected := 1
    interactiveTree := tree.Root("Menu").
        Child("Home", "Settings", "Profile", "Logout").
        ItemStyleFunc(func(children tree.Children, i int) lipgloss.Style {
            if i == selected {
                return lipgloss.NewStyle().Foreground(lipgloss.Color("201")).Bold(true)
            }
            return lipgloss.NewStyle()
        })

    fmt.Println("Simple tree:")
    fmt.Println(simpleTree)
    fmt.Println("\nFile tree:")
    fmt.Println(fileTree)
    fmt.Println("\nStyled tree:")
    fmt.Println(styledTree)
    fmt.Println("\nCustom indenter:")
    fmt.Println(customTree)
    fmt.Println("\nInteractive tree:")
    fmt.Println(interactiveTree)
}
```

## Features

- **CSS-like API**: Declarative styling with familiar properties
- **Color Support**: ANSI 16, 256, and true color with adaptive colors
- **Text Formatting**: Bold, italic, underline, strikethrough, blink, faint
- **Layout**: Padding, margins, alignment, width/height constraints
- **Borders**: Various border styles with selective edge control
- **Layout Utilities**: Join, place, and measure functions
- **Custom Renderers**: Support for multiple output targets (SSH, etc.)
- **Specialized Components**: Tables, lists, and trees with styling
- **Style Inheritance**: Compose and inherit styles
- **Terminal Detection**: Automatic capability detection and degradation
- **Transform Functions**: Custom text transformations

## Use Cases

Lip Gloss is ideal for:
- CLI tools with styled output
- Interactive terminal applications (TUIs)
- Progress indicators and status displays
- Data tables and structured logs
- SSH server interfaces
- Bubble Tea applications (view layer)
- Any terminal application requiring visual polish

## Integration

Lip Gloss integrates seamlessly with:
- **Bubble Tea**: For building interactive TUIs
- **Charmbracelet ecosystem**: Gum, Glow, Huh, etc.
- **Custom SSH servers**: Per-client rendering
- **Testing**: Explicit color profiles for CI