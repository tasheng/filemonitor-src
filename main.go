package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"github.com/fsnotify/fsnotify"
)

func main() {
	watchPath := "."
	if len(os.Args) >= 2 {
		watchPath = os.Args[1]
	}

	// Initialize watcher
	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		log.Fatal(err)
	}
	defer watcher.Close()

	// Go routine to handle events
	go func() {
		for {
			select {
			case event, ok := <-watcher.Events:
				if !ok {
					return
				}
				// We only care about file creation
				if event.Op&fsnotify.Create == fsnotify.Create {
					fmt.Printf("NEW FILE: %s\n", event.Name)

					// If it's a new directory, we need to watch it too
					info, err := os.Stat(event.Name)
					if err == nil && info.IsDir() {
						err = addRecursive(watcher, event.Name)
						if err != nil {
							fmt.Printf("Error adding new directory %s: %v\n", event.Name, err)
						}
					}
				}
			case err, ok := <-watcher.Errors:
				if !ok {
					return
				}
				log.Println("error:", err)
			}
		}
	}()

	// Add the path recursively to the watcher
	err = addRecursive(watcher, watchPath)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Printf("Monitoring %s for new file creations... (Ctrl+C to exit)\n", watchPath)

	// Block forever; OS will handle Ctrl-C by terminating the process immediately
	select {}
}

func addRecursive(watcher *fsnotify.Watcher, path string) error {
	return filepath.Walk(path, func(walkPath string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			err = watcher.Add(walkPath)
			if err != nil {
				return err
			}
		}
		return nil
	})
}
