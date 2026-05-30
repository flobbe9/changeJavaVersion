package main

import (
	"bufio"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
	"syscall"

	"stringUtils"
	"utils"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// TODO: try to use os.setEnv instead of refreshenv
func main() {
	isRunningAsAdmin := isRunningAsAdmin();

	defer func() {
		// make sure not to close the new terminal when finished
		if (!isRunningAsAdmin) {
			awaitUserTermination();
		}
	}();
		
	if (!isRunningAsAdmin) {
		err := rerunAsAdmin();
		
		if (err != nil) {
			fmt.Println(err);
		}
		
		return;
	}

	javaVersion, err := promptJavaVersion();
	if (err != nil) {
		fmt.Println(err);
		return;
	}
	javaDir := JAVA_VERSIONS()[javaVersion];

	err = validateJavaDir(javaDir);
	if err != nil {
		fmt.Println(err);
		return;
	}
	
	err = setWinEnv(JAVA_HOME, javaDir);
	if (err != nil) {
		fmt.Println(err);
		return;
	}

	err = moveUpInPath(javaDir);
	if (err != nil) {
		fmt.Println(err);
		return;
	}
	
	fmt.Printf("Updated JAVA_HOME and the PATH to: '%v'\n\n", javaDir);
	fmt.Println(`Run 'Import-Module $env:ChocolateyInstall\helpers\chocolateyProfile.psm1 && refreshenv' in your terminal for the change to take effect.`);
}

func moveUpInPath(javaDir string) error {
	path := os.Getenv(PATH);

	// append "\bin"
	if (!stringUtils.EndsWith(javaDir, `\`)) {
		javaDir += `\`;
	}
	javaDir += `bin`;
	
	path = javaDir + PATH_DELIMITER + strings.Replace(path, javaDir, "", 1);

	err := setWinEnv(PATH, path);

	return err;
}

func validateJavaDir(javaDir string) error {
	if exists, miscErr := utils.DirExists(javaDir); !exists {
		err := fmt.Errorf("Invalid java dir '%v'.", javaDir);
		// case: something went wrong while checking the dir
		if (miscErr != nil) {
			return miscErr;
		}
		// case: dir path is fine but does not exist
		fmt.Println("This directory does not exist.");
		return err;
	}

	return nil;
}

// Prompt the user for the java version they want to set. Make sure to only accept versions from [JAVA_VERSIONS()]. 
// Will repeat the prompt if the input was invalid.
//
// Return the java version and nil or "" and the error
func promptJavaVersion() (string, error) {
	fmt.Print("Java version: ", JAVA_VERSIONS_KEYS_FORMATTED(), " ");

	return promptJavaVersionRecursive();
}

func promptJavaVersionRecursive() (string, error) {
	reader := bufio.NewReader(os.Stdin);
	userInput, err := reader.ReadString('\n');
	if (err != nil) {
		return "", err;
	}
	
	// TODO: understand reader better, how to avoid having to trim?
	userInput = strings.Trim(userInput, "\r\n");

	// repeat the prompt until the input is a valid int
	if (!isValidJavaVersion(userInput)) {
		fmt.Println("Invalid input. Please choose one of these Java versions:", JAVA_VERSIONS_KEYS_FORMATTED(), " ");
		return promptJavaVersionRecursive();
	}

	return userInput, err;
}

// Restarts this go executable with admin priviledges. This will prompt the user to grant those. 
// 
// Returns an error if [windows.ShellExecute] threw one
func rerunAsAdmin() error {
	verbPtr, _ := syscall.UTF16PtrFromString("runas");

	exe, _ := os.Executable(); // the executable of this go program
	exePtr, _ := syscall.UTF16PtrFromString(exe);

	cwd, _ := os.Getwd();
	cwdPtr, _ := syscall.UTF16PtrFromString(cwd);

	args := strings.Join(os.Args[1:], " ") // args passed to this go program
	argsPtr, _ := syscall.UTF16PtrFromString(args);

	err := windows.ShellExecute(
		0,
		verbPtr,
		exePtr,
		argsPtr,
		cwdPtr,
		int32(windows.SW_NORMAL),
	);

	return err;
}

func setWinEnv(envKey, envValue string) error {
	// open the system environment key
	key, err := registry.OpenKey(
		registry.LOCAL_MACHINE,
		`SYSTEM\CurrentControlSet\Control\Session Manager\Environment`,
		registry.SET_VALUE,
	)

	// case: no admin priviledges
	if err != nil {
		return err;
	}

	defer key.Close();

	err = key.SetStringValue(envKey, envValue);
	if err != nil {
		return err;
	}

	return nil;
}

// Runs [command] in a new windows terminal and waits for the user to close it by pressing any key. 
// Uses [windows.ShellExecute].
//
// [asAdmin] - whether to require admin priviledges for the new terminal. Will return with an error if not granted
func winCmd(command string, asAdmin bool) error {
	verbPtr, _ := syscall.UTF16PtrFromString("open");
	if (asAdmin) {
		verbPtr, _ = syscall.UTF16PtrFromString("runas");
	}

	exePtr, _ := syscall.UTF16PtrFromString("pwsh.exe");

	cwd, _ := os.Getwd();
	cwdPtr, _ := syscall.UTF16PtrFromString(cwd);

	// 'pause' will wait for any user input before closing the terminal. This is for the user to be able to read the command's output
	argsPtr, _ := syscall.UTF16PtrFromString(fmt.Sprintf("-NoExit -Command %v", command));

	err := windows.ShellExecute(
		0,
		verbPtr,
		exePtr,
		argsPtr,
		cwdPtr,
		int32(windows.SW_NORMAL));

	if (err != nil) {
		fmt.Println(err);
		return err;
	}

	return nil;
}

// Indicates whether this go program is beeing run with admin priviledges.
func isRunningAsAdmin() bool {
	// try to open the main hard drive which should exist on any windows machine and be named exactly the same. 
	// Therefore an error can only mean missing admin priviledges
    _, err := os.Open("\\\\.\\PHYSICALDRIVE0"); 
    return err == nil;
}

// Keep the terminal open until user presses the 'Enter' key.
//
// Useful for awaiting output to be printed to the console before program exit.
func awaitUserTermination() {
	fmt.Println("\nPress 'Enter' to exit...");
	fmt.Scanln();
}

func isValidJavaVersion(javaVersion string) bool {
	_, ok := JAVA_VERSIONS()[javaVersion];
	return ok;
}

const JAVA_HOME = "JAVA_HOME";
const PATH = "PATH";
const PATH_DELIMITER = ";";

// Map of java versions and their dir paths. The path must not include the '/bin' directory
//
// Returns the plain java version as key and the path as value
func JAVA_VERSIONS() map[string]string {
	return map[string]string{
		"17": `C:\Program Files\Eclipse Adoptium\jdk-17.0.16.8-hotspot`,
		"21": `C:\Program Files\Eclipse Adoptium\jdk-21.0.8.9-hotspot`,
		"25": `C:\Program Files\Eclipse Adoptium\jdk-25.0.1.8-hotspot`,
	}
}

// Return java versions as readable string like `[8, 11, 21, ...]`
func JAVA_VERSIONS_KEYS_FORMATTED() string {
	javaVersionKeys := slices.Collect(maps.Keys(JAVA_VERSIONS()));
	// sort ascending
	slices.Sort(javaVersionKeys);

	return fmt.Sprintf("[%v]", strings.Join(javaVersionKeys, ","));
}