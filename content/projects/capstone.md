---
title: Capstone Project
heading: Video Guidance System for Automated Drone Flight
caption: Video Guidance System for Automated Drone Flight
thumbnail: /contents/images/thumbnails/capstone.jpg
order: 4
---
Landing a drone accurately is the hardest part about operating it, especially if the operator is far from the landing zone. The goal behind this project is to automate the process of landing. The system is designed to “talk” to the drone to try to center it with the right orientation and then proceed to send the control signal for the landing subroutine.

### Hardware:

<figure>
  <img src="/contents/images/projects/capstone/hardware_block_diagram.png" style="width:80%">
  <figcaption>Hardware block diagram of the system</figcaption>
</figure>

<br>
<br>

The hardware was comprised of a portable processing unit, in this case we used a [Raspberry Pi](https://en.wikipedia.org/wiki/Raspberry_Pi), and an image sensor, which was a simple [Raspberry Pi camera](https://www.raspberrypi.org/products/camera-module/). To help identify the drone an LEDs attachment is attached to the bottom of the drone. The LEDs were configured in non-symmetrical way for direction recognition (to know which way the drone is pointing). The communication between the drone attachment and Raspberry Pi was established using Xbees.

<br>

<div class="row">
  <div class="col-sm-5">
    <img src="/contents/images/projects/capstone/sketch_drone.png" style="width:90%">
    <figcaption class="text-left" style="text-indent:7em">LEDs attachment sketch</figcaption>
  </div>
  <div class="col-sm-1"></div>
  <div class="col-sm-5">
    <img src="/contents/images/projects/capstone/hardware_atta.png" style="width:100%">
    <figcaption class="text-left" style="text-indent:12em">LEDs attachment</figcaption>
  </div>
</div>

<br>
<br>

<div class="row">
  <div class="col-sm-5">
    <img src="/contents/images/projects/capstone/circuit_diag_pi.png" style="width:100%">
    <figcaption class="text-left" style="text-indent:7em">Circuit diagram of the Raspberry Pi</figcaption>
  </div>
  <div class="col-sm-1"></div>
  <div class="col-sm-5">
    <img src="/contents/images/projects/capstone/circuit_diag_drone_att.png" style="width:87%">
    <figcaption class="text-left" style="text-indent:12em">Circuit diagram of drone's attachment</figcaption>
  </div>
</div>

<br>

### Software:

<figure>
  <img src="/contents/images/projects/capstone/software_blck_diagram.png" style="width:80%">
  <figcaption>Software block diagram</figcaption>
</figure>

<br>

The Software that was developed was a mixture of image processing (filtering, thresholding, convolution) and machine learning (k-means).

#### <br> Image Preprocessing:

The first thing the algorithm does is to filter the static noise (i.e. sun, or a source of light) that could be mistaken by the software as an LED. To filter out the noise the algorithm takes two successive images, one with the LEDs ON, and another with the LEDs OFF, then perform image subtraction so that we are only left with the LEDs. To achieve this, the LEDs has to be flashed at the same frequency as the camera's frequency of taking pictures

<br>

<div class="row">
  <div class="col-sm-4">
    <img src="/contents/images/projects/capstone/leds_off.png" style="width:100%">
    <figcaption>LEDs OFF with Noise presence</figcaption>
  </div>
  <div class="col-sm-4">
    <img src="/contents/images/projects/capstone/leds_ON.png" style="width:100%">
    <figcaption>LEDs ON with Noise presence</figcaption>
  </div>
  <div class="col-sm-4">
    <img src="/contents/images/projects/capstone/leds_result.png" style="width:100%">
    <figcaption>LEDs ON with No Noise presence</figcaption>
  </div>
</div>

<br>
<br>

To accentuate the LEDs and minimize the surrounding, a [Template-matching](https://en.wikipedia.org/wiki/Template_matching) with a Gaussian filter is performed on the image.

<br>
<br>

<div class="row">
  <div class="col-sm-6">
    <img src="/contents/images/projects/capstone/gaussian_filter.png" style="width:40%">
    <figcaption>Gaussian Filter kernel</figcaption>
  </div>
  <div class="col-sm-6">
    <img src="/contents/images/projects/capstone/after_template_matching.png" style="width:50%">
    <figcaption>Image after Template-matching</figcaption>
  </div>
</div>

<br>
<br>

#### K-Means:

The [K-means](https://en.wikipedia.org/wiki/K-means_clustering) algorithm is used to cluster the bright pixels (i.e. LEDs) together so that the processing afterwards will have less pixels to work with, thus making it less computationally intensive. The basic idea behind K-means clustering is grouping points that are closer to a given centroids (randomly generated points), how close the points are to a certain centroid depends on their [Euclidean distance](https://en.wikipedia.org/wiki/Euclidean_distance) to that centroid compared to other centroids.

<img src="/contents/images/projects/capstone/kmeans.gif" style="width:50%">
<figcaption>K-means with 4 centroids</figcaption>

<br>

#### Collinearity and L-shape search:

Collinearity and L-shape search are the recognition phase of the algorithm. The configuration of the LEDs was chosen for easy identification of drone position and orientation. After clustering the bright pixels using the K-means algorithm, the system begins to search for the points (i.e bright spots) that are collinear (i.e. in a straight line). Then begins to search for the L-shape that distinguishes the drone position from any possible noise. After finding the collinear points, the algorithm loops through every triplet and searches for a centroid at right angles to the line of collinearity. After locating the L-shape that the LEDs form, the algorithm draws an 'L' and superimpose it on the actual shape.

<br>
<img src="/contents/images/projects/capstone/coll_search.png">
<figcaption>Collinearity search</figcaption>
<br>
<img src="/contents/images/projects/capstone/final_image_.png" style="width:40%">
<figcaption>Superimposed 'L' on the position and direction of the drone attachment (drone)</figcaption>

<br>
<br>
<br>
<br>
<br>

<figure style="text-align:center">
  <iframe width="560" height="315" src="https://www.youtube.com/embed/Z352KWhngnM" frameborder="0" allowfullscreen></iframe>
</figure>

<br>
<br>
<br>
<br>

<div class="page-header"></div>

<br>
<br>
<br>
