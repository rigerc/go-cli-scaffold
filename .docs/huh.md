# Huh

Huh is a simple, powerful library for building interactive forms and prompts in the terminal, with support for accessibility features.

## Overview

Huh provides a rich set of form components that can be used to build interactive terminal UIs. It integrates seamlessly with Bubble Tea and offers accessible mode support for screen readers.

## Installation

```bash
go get github.com/charmbracelet/huh
```

## Basic Usage

### Single Input Field

```go
var name string

huh.NewInput().
    Title("What's your name?").
    Value(&name).
    Run() // blocking...

fmt.Printf("Hey, %s!\n", name)
```

### Creating a Complete Form

```go
package main

import (
    "log"
    "github.com/charmbracelet/huh"
)

var (
    burger       string
    toppings     []string
    sauceLevel   int
    name         string
    instructions string
    discount     bool
)

func main() {
    form := huh.NewForm(
        huh.NewGroup(
            huh.NewSelect[string]().
                Title("Choose your burger").
                Options(
                    huh.NewOption("Charmburger Classic", "classic"),
                    huh.NewOption("Chickwich", "chickwich"),
                    huh.NewOption("Fishburger", "fishburger"),
                    huh.NewOption("Charmpossible™ Burger", "charmpossible"),
                ).
                Value(&burger),

            huh.NewMultiSelect[string]().
                Title("Toppings").
                Options(
                    huh.NewOption("Lettuce", "lettuce").Selected(true),
                    huh.NewOption("Tomatoes", "tomatoes").Selected(true),
                    huh.NewOption("Jalapeños", "jalapeños"),
                    huh.NewOption("Cheese", "cheese"),
                    huh.NewOption("Vegan Cheese", "vegan cheese"),
                    huh.NewOption("Nutella", "nutella"),
                ).
                Limit(4).
                Value(&toppings),

            huh.NewSelect[int]().
                Title("How much Charm Sauce do you want?").
                Options(
                    huh.NewOption("None", 0),
                    huh.NewOption("A little", 1),
                    huh.NewOption("A lot", 2),
                ).
                Value(&sauceLevel),
        ),

        huh.NewGroup(
            huh.NewInput().
                Title("What's your name?").
                Value(&name).
                Validate(func(str string) error {
                    if str == "Frank" {
                        return errors.New("Sorry, we don't serve customers named Frank.")
                    }
                    return nil
                }),

            huh.NewText().
                Title("Special Instructions").
                CharLimit(400).
                Value(&instructions),

            huh.NewConfirm().
                Title("Would you like 15% off?").
                Value(&discount),
        ),
    )

    err := form.Run()
    if err != nil {
        log.Fatal(err)
    }

    if !discount {
        fmt.Println("What? You didn't take the discount?!")
    }
}
```

## Field Types

### Input Field
Single-line text input with validation.

```go
huh.NewInput().
    Title("What's for lunch?").
    Prompt("?").
    Validate(isFood).
    Value(&lunch)
```

### Select Field
Single selection from predefined options.

```go
huh.NewSelect[string]().
    Title("Pick a country.").
    Options(
        huh.NewOption("United States", "US"),
        huh.NewOption("Germany", "DE"),
        huh.NewOption("Brazil", "BR"),
        huh.NewOption("Canada", "CA"),
    ).
    Value(&country)
```

### MultiSelect Field
Multiple selection from predefined options with limits.

```go
huh.NewMultiSelect[string]().
    Options(
        huh.NewOption("Lettuce", "Lettuce").Selected(true),
        huh.NewOption("Tomatoes", "Tomatoes").Selected(true),
        huh.NewOption("Charm Sauce", "Charm Sauce"),
        huh.NewOption("Jalapeños", "Jalapeños"),
        huh.NewOption("Cheese", "Cheese"),
        huh.NewOption("Vegan Cheese", "Vegan Cheese"),
        huh.NewOption("Nutella", "Nutella"),
    ).
    Title("Toppings").
    Limit(4).
    Value(&toppings)
```

### Text Field
Multi-line text input with character limits.

```go
huh.NewText().
    Title("Tell me a story.").
    Validate(checkForPlagiarism).
    Value(&story)
```

### Confirm Field
Yes/No confirmation prompt.

```go
huh.NewConfirm().
    Title("Are you sure?").
    Affirmative("Yes!").
    Negative("No.").
    Value(&confirm)
```

## Dynamic Forms

You can create dynamic forms that update based on previous selections using `TitleFunc` and `OptionsFunc`:

```go
huh.NewSelect[string]().
    Value(&state).
    Height(8).
    TitleFunc(func() string {
        switch country {
        case "United States":
            return "State"
        case "Canada":
            return "Province"
        default:
            return "Territory"
        }
    }, &country).
    OptionsFunc(func() []huh.Option[string] {
        opts := fetchStatesForCountry(country)
        return huh.NewOptions(opts...)
    }, &country)
```

## Integration with Bubble Tea

Huh forms can be integrated into Bubble Tea applications:

```go
package main

import (
    "fmt"
    "github.com/charmbracelet/bubbletea"
    "github.com/charmbracelet/huh"
)

type Model struct {
    form *huh.Form
}

func NewModel() Model {
    return Model{
        form: huh.NewForm(
            huh.NewGroup(
                huh.NewSelect[string]().
                    Key("class").
                    Options(huh.NewOptions("Warrior", "Mage", "Rogue")...).
                    Title("Choose your class"),

                huh.NewSelect[int]().
                    Key("level").
                    Options(huh.NewOptions(1, 20, 9999)...).
                    Title("Choose your level"),
            ),
        )
    }
}

func (m Model) Init() tea.Cmd {
    return m.form.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    form, cmd := m.form.Update(msg)
    if f, ok := form.(*huh.Form); ok {
        m.form = f
    }
    return m, cmd
}

func (m Model) View() string {
    if m.form.State == huh.StateCompleted {
        class := m.form.GetString("class")
        level := m.form.GetInt("level")
        return fmt.Sprintf("You selected: %s, Lvl. %d", class, level)
    }
    return m.form.View()
}
```

## Spinner Component

Huh also includes a spinner component for showing progress during background tasks:

```go
err := spinner.New().
    Title("Making your burger...").
    Action(makeBurger).
    Run()

fmt.Println("Order up!")
```

With context and specific spinner type:

```go
go makeBurger()

err := spinner.New().
    Type(spinner.Line).
    Title("Making your burger...").
    Context(ctx).
    Run()

fmt.Println("Order up!")
```

## Accessibility

Huh supports an accessible mode that replaces TUIs with standard prompts for better screen reader compatibility:

```go
accessibleMode := os.Getenv("ACCESSIBLE") != ""
form.WithAccessible(accessibleMode)
```

## Features

- **Multiple field types**: Input, Select, MultiSelect, Text, Confirm
- **Validation**: Built-in field validation with custom functions
- **Dynamic forms**: Fields that update based on previous selections
- **Bubble Tea integration**: Seamless integration with Bubble Tea applications
- **Accessibility mode**: Screen reader friendly prompts
- **Spinner component**: Progress indicators for background tasks
- **Customizable styling**: Extensive customization options
- **Keyboard navigation**: Full keyboard support
- **Groups**: Organize fields into logical groups