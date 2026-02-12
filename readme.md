# Temperature Convertion Program with Golang

### Description

Simple command-line application written in Go to calculate temperature by convert celcius base temperature to Reamur, Fahrenheit, or Kelvin. The program asks the user to input a temperature value and then convert it to another temperature basis.

### Features

This project demonstrates:
- Creating custom packages
- Basic CLI interaction
- Calculate user's input

## Package Used

### Main Package

Entry point of the application

Utility:
- Create interactivity using fmt scan and print
- Accept user input from terminal
- Call the temperature convertion function from lib package

### fmt Package

Utility:
- Print output to terminal (fmt.Print)
- Read user input (fmt.Scan)

### lib Package

Utility:
- Receive temperature target basis
- Receive celcius value
- Calculate the temperature convertion
- Return convertion results
- Return erroe if no match temperature basis

### Screenshot
![screenshot](./img/Screenshot%20from%202026-02-12%2017-21-29.png)