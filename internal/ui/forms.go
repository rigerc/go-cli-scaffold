package ui

import (
	"errors"
	"fmt"
	"os"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/huh/spinner"
)

// FormConfig holds configuration for generating forms
type FormConfig struct {
	Accessible bool
	Theme      *huh.Theme
}

// DefaultFormConfig returns a default configuration for forms
func DefaultFormConfig() *FormConfig {
	return &FormConfig{
		Accessible: os.Getenv("ACCESSIBLE") != "",
		Theme:      huh.ThemeCharm(),
	}
}

// InputForm creates a single input field form
func InputForm(title string, value *string, validators ...func(string) error) error {
	config := DefaultFormConfig()

	form := huh.NewInput().
		Title(title).
		Value(value).
		Validate(func(str string) error {
			for _, validator := range validators {
				if err := validator(str); err != nil {
					return err
				}
			}
			return nil
		})

	if config.Accessible {
		form.WithAccessible(true)
	}

	return form.Run()
}

// SelectForm creates a single selection form
func SelectForm[T comparable](title string, options []huh.Option[T], value *T) error {
	config := DefaultFormConfig()

	form := huh.NewSelect[T]().
		Title(title).
		Options(options...).
		Value(value)

	if config.Accessible {
		form.WithAccessible(true)
	}

	return form.Run()
}

// MultiSelectForm creates a multiple selection form
func MultiSelectForm[T comparable](title string, options []huh.Option[T], value *[]T, limit int) error {
	config := DefaultFormConfig()

	form := huh.NewMultiSelect[T]().
		Title(title).
		Options(options...).
		Value(value).
		Limit(limit)

	if config.Accessible {
		form.WithAccessible(true)
	}

	return form.Run()
}

// ConfirmForm creates a yes/no confirmation form
func ConfirmForm(title string, value *bool, affirmative, negative string) error {
	config := DefaultFormConfig()

	form := huh.NewConfirm().
		Title(title).
		Value(value).
		Affirmative(affirmative).
		Negative(negative)

	if config.Accessible {
		form.WithAccessible(true)
	}

	return form.Run()
}

// TextFormField creates a multi-line text input form
func TextFormField(title string, value *string, charLimit int, validators ...func(string) error) error {
	config := DefaultFormConfig()

	form := huh.NewText().
		Title(title).
		Value(value).
		CharLimit(charLimit).
		Validate(func(str string) error {
			for _, validator := range validators {
				if err := validator(str); err != nil {
					return err
				}
			}
			return nil
		})

	if config.Accessible {
		form.WithAccessible(true)
	}

	return form.Run()
}

// FormBuilder provides a fluent interface for building complex forms
type FormBuilder struct {
	groups []*huh.Group
	config *FormConfig
}

// NewFormBuilder creates a new form builder
func NewFormBuilder() *FormBuilder {
	return &FormBuilder{
		groups: make([]*huh.Group, 0),
		config: DefaultFormConfig(),
	}
}

// WithAccessible sets the accessible mode for the form
func (fb *FormBuilder) WithAccessible(accessible bool) *FormBuilder {
	fb.config.Accessible = accessible
	return fb
}

// WithTheme sets the theme for the form
func (fb *FormBuilder) WithTheme(theme *huh.Theme) *FormBuilder {
	fb.config.Theme = theme
	return fb
}

// AddGroup adds a new group to the form
func (fb *FormBuilder) AddGroup(fields ...huh.Field) *FormBuilder {
	group := huh.NewGroup(fields...)
	fb.groups = append(fb.groups, group)
	return fb
}

// AddInput adds an input field to a new group
func (fb *FormBuilder) AddInput(title string, value *string, validators ...func(string) error) *FormBuilder {
	input := huh.NewInput().
		Title(title).
		Value(value).
		Validate(func(str string) error {
			for _, validator := range validators {
				if err := validator(str); err != nil {
					return err
				}
			}
			return nil
		})
	return fb.AddGroup(input)
}

// AddSelectString adds a string select field to a new group
func (fb *FormBuilder) AddSelectString(title string, options []huh.Option[string], value *string) *FormBuilder {
	selectField := huh.NewSelect[string]().
		Title(title).
		Options(options...).
		Value(value)
	return fb.AddGroup(selectField)
}

// AddSelectInt adds an int select field to a new group
func (fb *FormBuilder) AddSelectInt(title string, options []huh.Option[int], value *int) *FormBuilder {
	selectField := huh.NewSelect[int]().
		Title(title).
		Options(options...).
		Value(value)
	return fb.AddGroup(selectField)
}

// AddMultiSelectString adds a string multi-select field to a new group
func (fb *FormBuilder) AddMultiSelectString(title string, options []huh.Option[string], value *[]string, limit int) *FormBuilder {
	multiSelect := huh.NewMultiSelect[string]().
		Title(title).
		Options(options...).
		Value(value).
		Limit(limit)
	return fb.AddGroup(multiSelect)
}

// AddMultiSelectInt adds an int multi-select field to a new group
func (fb *FormBuilder) AddMultiSelectInt(title string, options []huh.Option[int], value *[]int, limit int) *FormBuilder {
	multiSelect := huh.NewMultiSelect[int]().
		Title(title).
		Options(options...).
		Value(value).
		Limit(limit)
	return fb.AddGroup(multiSelect)
}

// AddConfirm adds a confirm field to a new group
func (fb *FormBuilder) AddConfirm(title string, value *bool, affirmative, negative string) *FormBuilder {
	confirm := huh.NewConfirm().
		Title(title).
		Value(value).
		Affirmative(affirmative).
		Negative(negative)
	return fb.AddGroup(confirm)
}

// AddText adds a text field to a new group
func (fb *FormBuilder) AddText(title string, value *string, charLimit int, validators ...func(string) error) *FormBuilder {
	text := huh.NewText().
		Title(title).
		Value(value).
		CharLimit(charLimit).
		Validate(func(str string) error {
			for _, validator := range validators {
				if err := validator(str); err != nil {
					return err
				}
			}
			return nil
		})
	return fb.AddGroup(text)
}

// Build creates and runs the form
func (fb *FormBuilder) Build() error {
	if len(fb.groups) == 0 {
		return errors.New("no groups added to form")
	}

	form := huh.NewForm(fb.groups...)

	if fb.config.Accessible {
		form = form.WithAccessible(true)
	}

	return form.Run()
}

// Common validators
var (
	// Required validates that a string is not empty
	Required = func(str string) error {
		if str == "" {
			return errors.New("this field is required")
		}
		return nil
	}

	// MinLength validates that a string meets minimum length
	MinLength = func(min int) func(string) error {
		return func(str string) error {
			if len(str) < min {
				return fmt.Errorf("must be at least %d characters", min)
			}
			return nil
		}
	}

	// MaxLength validates that a string doesn't exceed maximum length
	MaxLength = func(max int) func(string) error {
		return func(str string) error {
			if len(str) > max {
				return fmt.Errorf("must be no more than %d characters", max)
			}
			return nil
		}
	}

	// EmailFormat validates email format
	EmailFormat = func(str string) error {
		if str == "" {
			return nil // Allow empty if not required
		}
		// Basic email validation
		if len(str) < 3 || str[0] == '@' || str[len(str)-1] == '@' {
			return errors.New("invalid email format")
		}
		atCount := 0
		for _, char := range str {
			if char == '@' {
				atCount++
			}
		}
		if atCount != 1 {
			return errors.New("invalid email format")
		}
		return nil
	}
)

// Helper functions for creating options
var (
	// StringOptions creates string options from a slice of strings
	StringOptions = func(values ...string) []huh.Option[string] {
		options := make([]huh.Option[string], len(values))
		for i, value := range values {
			options[i] = huh.NewOption(value, value)
		}
		return options
	}

	// IntOptions creates int options from a slice of ints
	IntOptions = func(values ...int) []huh.Option[int] {
		options := make([]huh.Option[int], len(values))
		for i, value := range values {
			options[i] = huh.NewOption(fmt.Sprintf("%d", value), value)
		}
		return options
	}

	// StringOptionsWithLabels creates string options with custom labels
	StringOptionsWithLabels = func(pairs ...string) []huh.Option[string] {
		if len(pairs)%2 != 0 {
			panic("pairs must be even number of strings (label, value)")
		}
		options := make([]huh.Option[string], len(pairs)/2)
		for i := 0; i < len(pairs); i += 2 {
			options[i/2] = huh.NewOption(pairs[i], pairs[i+1])
		}
		return options
	}
)

// SpinnerAction wraps a function with a spinner
func SpinnerAction(title string, action func() error) error {
	var actionErr error
	wrappedAction := func() {
		actionErr = action()
	}

	err := spinner.New().
		Title(title).
		Action(wrappedAction).
		Run()

	if err != nil {
		return err
	}

	return actionErr
}

// Example usage functions

// SimpleInputForm demonstrates a basic input form
func SimpleInputForm() error {
	var name string
	return InputForm("What's your name?", &name, Required)
}

// ConfirmationForm demonstrates a confirmation form
func ConfirmationForm() error {
	var confirmed bool
	return ConfirmForm("Do you want to continue?", &confirmed, "Yes", "No")
}

// MultiFieldForm demonstrates a multi-field form using FormBuilder
func MultiFieldForm() error {
	var (
		name        string
		email       string
		role        string
		features    []string
		description string
		confirmed   bool
	)

	return NewFormBuilder().
		AddInput("Name", &name, Required, MinLength(2)).
		AddInput("Email", &email, Required, EmailFormat).
		AddSelectString("Role", StringOptionsWithLabels("Developer", "dev", "Designer", "designer", "Manager", "manager"), &role).
		AddMultiSelectString("Features", StringOptions("Authentication", "Database", "API", "UI", "Testing"), &features, 3).
		AddText("Description", &description, 500, MaxLength(500)).
		AddConfirm("Confirm submission", &confirmed, "Submit", "Cancel").
		Build()
}

// DynamicForm demonstrates dynamic form creation
func DynamicForm() error {
	var (
		country string
		state   string
	)

	// First, select country
	err := SelectForm("Select your country",
		StringOptionsWithLabels("United States", "US", "Canada", "CA", "Other", "other"),
		&country)
	if err != nil {
		return err
	}

	// Then, select state/province based on country
	var stateOptions []huh.Option[string]
	switch country {
	case "US":
		stateOptions = StringOptionsWithLabels("California", "CA", "New York", "NY", "Texas", "TX")
	case "CA":
		stateOptions = StringOptionsWithLabels("Ontario", "ON", "Quebec", "QC", "British Columbia", "BC")
	default:
		stateOptions = StringOptions("N/A")
	}

	return SelectForm("Select your state/province", stateOptions, &state)
}