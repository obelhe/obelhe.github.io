---
title: Media Center
heading: Media Center on Microcontroller
caption: Media Center on ARM Cortex M3 LPC1768
thumbnail: /contents/images/thumbnails/corte_m3_arm.jpg
order: 3
---
In this project, a Media Center was implemented on [MCB 1700 board](http://www.keil.com/support/man/docs/mcb1700/mcb1700_su_components.htm) with [LPC1768](http://www.keil.com/dd/chip/4868.htm) microcontroller onboard, an [ARM Cortex-M3](http://www.arm.com/products/processors/cortex-m/cortex-m3.php) processor clocked at 150MHz, 512Kb on-chip flash, joystick, and an LCD for graphical interface. The development was done using [MDK (Microcontroller Development Kit)](http://www2.keil.com/mdk5/) The graphical interphace was implemented on the LCD, with its functionality including:

- A Photo Gallery
- An mp3 player
- Games

<br>

<figure>
  <img src="https://i.imgur.com/rw034Z9.png" style="width:40%">
  <figcaption>MCB 1700 board</figcaption>
</figure>

## Media Center layout

To keep track of the different functionalities selected by the user, a global variable `page` was created, `page=0` being the home menu. The variable `page` will get updated based on the user’s choices. Along with the page number, a `line`, which is also a global variable that was created to track the user's selection from the options provided (Audio stream, Photos, Game) and display the selected option by calling its function. The crusor ">" was to help the user navigate the media center, and is controlled using the joystick on the board.

<br>

<figure>
  <img src="https://i.imgur.com/3zlV1Ez.png" style="width:30%">
  <figcaption>MC layout</figcaption>
</figure>

## Audio Streaming

After the user selects the “Audio Streaming” option from the media center’s homepage, a custome-made function will be called to start streaming audio via USB from the PC to the dev board. The USB was used to connect to the PC, and disconnect when signaled to exit from the player, it worked by disabling the [NVIC (Nested Vectored Interrupt Controller)](http://infocenter.arm.com/help/index.jsp?topic=/com.arm.doc.dui0471h/BABJGGFH.html) that was responsible for starting the stream. The potentiometer on the board was used as adjust the volume of the on-board speaker. Counter clockwise rotation of the pot increases the volume, whereas clockwise rotation to the pot decreases the volume.

## Photo Gallery

The pictures that ere to be displayed on the LCD has to be converted to bitmaps, which were then converted to a C file that is then read into the program as an array of unsigned chars- unsigned char can hold a value in the range of 0 to 255, which is enough to represent 8-bit images. The LCD had a resolution of 640x420px, which meant that the images had to be resized before turned into a bitmap in order to fit the LCD perfectly.

## Game

This part of the Media Menter was the biggest in term of memory usage. The game that was implemented was a modified version of Highway Madness. The premise behind the game was that a user controls a car (with the joystick) and try to avoid other cars while also trying to get as many gold coins as possible, then those gold coins would be used to unlock more images from the Photo Gallery as a reward system.

First to set the environment (Highway and cars), stock photos of a three–line highways, and cars were edited so they can fit onto the LCD.

<br>
<br>

<div class="row">
  <div class="col-sm-4">
    <img src="/contents/images/projects/Media%20Center/SimpleYellowCarTopView.png" style="width:40%">
    <figcaption>CPU-Car 1</figcaption>
  </div>
  <div class="col-sm-4">
    <img src="/contents/images/projects/Media%20Center/SimpleDarkBlueCarTopView.png" style="width:40%">
    <figcaption>CPU-Car 2</figcaption>
  </div>
  <div class="col-sm-4">
    <img src="/contents/images/projects/Media%20Center/SimpleOrangeCarTopView.png" style="width:40%">
    <figcaption>CPU-Car 3</figcaption>
  </div>
</div>

<br>

<div class="row">
  <div class="col-sm-4">
    <img src="/contents/images/projects/Media%20Center/SimplePinkCarTopView.png" style="width:40%">
    <figcaption>User's car</figcaption>
  </div>
  <div class="col-sm-4">
    <img src="/contents/images/projects/Media%20Center/Threelanes.png" style="width:70%">
    <figcaption><br>Three lane highway</figcaption>
  </div>
  <div class="col-sm-4">
    <img src="/contents/images/projects/Media%20Center/goldbitcoin-800px.png" style="width:80%">
    <figcaption>Gold coin</figcaption>
  </div>
</div>

<br>
<br>

The cars were superimposed on the background (the three-lane highway). The user is resnponsible for controlling the purple car at the bottom while the CPU handles all other cars. The user can move the car up, down, left, and right by using the joystick. Each car had it own function. For collision detection, 3 variables: `front_bumper`,`rear_bumper`, and `lane` were created to represent the cars and move them around the LCD. If the user’s car `front_bumper` value is in between `rear_bumper`, and `front_bumper` of the CPU-controlled car and both cars are at the same `lane`, then a collision has occurred, and thus the game is over. As for the gold coin, it generates randomly on the screen with the help of the [`rand()`](https://www.tutorialspoint.com/c_standard_library/c_function_rand.htm) function in C. The user’s score will be updated once the position of the gold coin is between the `front_bumper`, and `rear_bumper` of the user’s car, and have the same `lane` value.

#### User's Car

This function is responsible for polling the joystick's value and responds accordingly. If the user pressed right on the joystick, the function will delete the user’s car in it current position and prints it on the right lane while also updating the values for the `front_bumper`, and `rear_bumper`.

#### CPU-controlled cars

Each time a CPU-controlled car function is called, the car is moved by 20px downwards towards the user’s car.

#### Gold coin

When collision between the user’s car and the gold coin is detected, a variable `score` will be incremented by one. After that the coin will be generated randomly on the LCD

<br>
<br>
All the afromentioned functions are put inside an infinite while loop
<br>
<br>

<div class="row">
  <img src="/contents/images/projects/Media%20Center/game_cars.png" style="width:30%">
  <figcaption>Highway madness</figcaption>
</div>

<br>
<br>
The code for the game is available below.
<br>
<script src="https://gist.github.com/obelhe/11a16e7d2c40bcd39380153e2a2af27e.js"></script>

<div class="page-header"></div>
