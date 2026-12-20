package main

import (
    "os"
    "strings"
    "testing"
)

func TestMainPanicsWhenConfigFileIsMissing(t *testing.T) {
    t.Setenv("configPath", "missing-config-file.yaml")

    defer func() {
        recovered := recover()

        if recovered == nil {
            t.Fatal("ожидалась паника при отсутствии файла конфигурации")
        }

        message, ok := recovered.(string)
        if !ok {
            t.Fatalf("ожидалась строка в panic, получено: %T", recovered)
        }

        if !strings.Contains(message, "ошибка парсинга конфига") {
            t.Fatalf("неожиданное сообщение panic: %s", message)
        }
    }()

    main()
}

func TestMainUsesConfigPathEnvironmentVariable(t *testing.T) {
    path := "main-test-invalid-config.yaml"

    if err := os.WriteFile(path, []byte("database: [invalid"), 0600); err != nil {
        t.Fatal(err)
    }
    defer os.Remove(path)

    t.Setenv("configPath", path)

    defer func() {
        recovered := recover()
        if recovered == nil {
            t.Fatal("ожидалась паника при некорректном YAML")
        }
    }()

    main()
}
