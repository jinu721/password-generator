package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	var (
		length  = flag.Int("length", 12, "Password length (1-256)")
		count   = flag.Int("count", 1, "Number of passwords to generate")
		lower   = flag.Bool("lower", true, "Include lowercase letters")
		upper   = flag.Bool("upper", true, "Include uppercase letters")
		numbers = flag.Bool("numbers", true, "Include numbers")
		symbols = flag.Bool("symbols", false, "Include special symbols")
		noLower = flag.Bool("no-lower", false, "Exclude lowercase letters")
		noUpper = flag.Bool("no-upper", false, "Exclude uppercase letters")
		noNumbers = flag.Bool("no-numbers", false, "Exclude numbers")
		help    = flag.Bool("help", false, "Show help message")
	)

	flag.Usage = showUsage
	flag.Parse()

	if *help {
		showUsage()
		return
	}

	// Handle exclusion flags
	if *noLower {
		*lower = false
	}
	if *noUpper {
		*upper = false
	}
	if *noNumbers {
		*numbers = false
	}

	config := &PasswordConfig{
		Length:         *length,
		IncludeLower:   *lower,
		IncludeUpper:   *upper,
		IncludeNumbers: *numbers,
		IncludeSymbols: *symbols,
	}

	if err := validateConfig(config); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if *count == 1 {
		password, err := config.generatePassword()
		if err != nil {
			fmt.Printf("Error generating password: %v\n", err)
			os.Exit(1)
		}
		fmt.Println(password)
	} else {
		passwords, err := generateMultiplePasswords(config, *count)
		if err != nil {
			fmt.Printf("Error generating passwords: %v\n", err)
			os.Exit(1)
		}
		
		fmt.Printf("Generated %d passwords:\n", *count)
		for i, password := range passwords {
			fmt.Printf("%d: %s\n", i+1, password)
		}
	}
}

func showUsage() {
	fmt.Println("Password Generator - Secure CLI Password Generator")
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  passgen [options]")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -length int       Password length (default: 12, max: 256)")
	fmt.Println("  -count int        Number of passwords to generate (default: 1)")
	fmt.Println("  -lower            Include lowercase letters (default: true)")
	fmt.Println("  -upper            Include uppercase letters (default: true)")
	fmt.Println("  -numbers          Include numbers (default: true)")
	fmt.Println("  -symbols          Include special symbols (default: false)")
	fmt.Println("  -no-lower         Exclude lowercase letters")
	fmt.Println("  -no-upper         Exclude uppercase letters")
	fmt.Println("  -no-numbers       Exclude numbers")
	fmt.Println("  -help             Show this help message")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  passgen                           # Generate 12-char password (letters + numbers)")
	fmt.Println("  passgen -length 20                # Generate 20-char password")
	fmt.Println("  passgen -symbols                  # Include special symbols")
	fmt.Println("  passgen -count 5                  # Generate 5 passwords")
	fmt.Println("  passgen -length 16 -symbols -count 3  # 3 passwords, 16 chars with symbols")
	fmt.Println("  passgen -no-numbers -symbols      # Only letters and symbols")
}