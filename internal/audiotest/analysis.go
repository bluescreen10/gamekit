package audiotest

import (
	"math"
	"math/cmplx"
)

// Channel returns one channel of interleaved stereo samples: 0 for left or 1
// for right.
func Channel(stereo []float32, channel int) []float32 {
	samples := make([]float32, len(stereo)/2)
	for i := range samples {
		samples[i] = stereo[i*2+channel]
	}
	return samples
}

// Mono returns the average of the two channels of interleaved stereo samples.
func Mono(stereo []float32) []float32 {
	samples := make([]float32, len(stereo)/2)
	for i := range samples {
		samples[i] = (stereo[i*2] + stereo[i*2+1]) / 2
	}
	return samples
}

// RMS returns the root mean square of samples, or zero for no samples.
func RMS(samples []float32) float64 {
	if len(samples) == 0 {
		return 0
	}
	var sum float64
	for _, value := range samples {
		sum += float64(value) * float64(value)
	}
	return math.Sqrt(sum / float64(len(samples)))
}

// Locate finds template in samples. It returns the frame where the best match
// starts, and the normalized correlation of the match: 1 for an exact copy at
// any level, and near 0 if samples does not contain template. Locate returns
// -1 and 0 if samples is shorter than template.
func Locate(samples, template []float32) (start int, correlation float64) {
	if len(samples) < len(template) || len(template) == 0 {
		return -1, 0
	}
	products := crossCorrelation(samples, template)
	templateEnergy := energy(template)

	// windowEnergy is the energy of samples[offset:offset+len(template)].
	windowEnergy := energy(samples[:len(template)])
	start = -1
	for offset := 0; offset+len(template) <= len(samples); offset++ {
		if offset > 0 {
			leaving := float64(samples[offset-1])
			entering := float64(samples[offset+len(template)-1])
			windowEnergy += entering*entering - leaving*leaving
		}
		if windowEnergy <= 0 {
			continue
		}
		score := products[offset] / math.Sqrt(templateEnergy*windowEnergy)
		if score > correlation {
			start, correlation = offset, score
		}
	}
	return start, correlation
}

// Frequency returns the frequency of a tone in samples, in hertz. It counts
// the rising zero crossings, and interpolates their positions between two
// samples. It returns zero if samples has fewer than two crossings.
func Frequency(samples []float32, sampleRate int) float64 {
	var first, last float64
	crossings := 0
	for i := 1; i < len(samples); i++ {
		before, after := float64(samples[i-1]), float64(samples[i])
		if before >= 0 || after < 0 {
			continue
		}
		position := float64(i-1) + before/(before-after)
		if crossings == 0 {
			first = position
		}
		last = position
		crossings++
	}
	if crossings < 2 {
		return 0
	}
	return float64(crossings-1) * float64(sampleRate) / (last - first)
}

// LargestGlitch returns the largest error of samples from a sine tone at a
// frequency, as a fraction of the amplitude of the tone. The samples of a
// sine tone obey x[n] = 2·cos(ω)·x[n-1] - x[n-2], so a clean tone gives
// almost zero. A lost buffer, a repeated buffer or a click gives a large
// value.
func LargestGlitch(samples []float32, frequency float64, sampleRate int) float64 {
	amplitude := math.Sqrt2 * RMS(samples)
	if amplitude == 0 || len(samples) < 3 {
		return 0
	}
	coefficient := 2 * math.Cos(2*math.Pi*frequency/float64(sampleRate))

	var largest float64
	for i := 2; i < len(samples); i++ {
		predicted := coefficient*float64(samples[i-1]) - float64(samples[i-2])
		largest = max(largest, math.Abs(float64(samples[i])-predicted))
	}
	return largest / amplitude
}

// energy returns the sum of the squares of samples.
func energy(samples []float32) float64 {
	var sum float64
	for _, value := range samples {
		sum += float64(value) * float64(value)
	}
	return sum
}

// crossCorrelation returns, for each offset into samples, the sum of the
// products of template and the samples from that offset. It uses the fast
// Fourier transform, so a capture of seconds takes milliseconds.
func crossCorrelation(samples, template []float32) []float64 {
	size := 1
	for size < len(samples)+len(template) {
		size *= 2
	}
	signal := make([]complex128, size)
	for i, value := range samples {
		signal[i] = complex(float64(value), 0)
	}
	pattern := make([]complex128, size)
	for i, value := range template {
		pattern[i] = complex(float64(value), 0)
	}

	fft(signal, false)
	fft(pattern, false)
	for i := range signal {
		signal[i] *= cmplx.Conj(pattern[i])
	}
	fft(signal, true)

	products := make([]float64, len(samples)-len(template)+1)
	for i := range products {
		products[i] = real(signal[i]) / float64(size)
	}
	return products
}

// fft transforms values in place with the radix-2 fast Fourier transform. The
// length of values must be a power of two. With inverse, it does the inverse
// transform without the division by the length.
func fft(values []complex128, inverse bool) {
	n := len(values)
	for i, j := 1, 0; i < n; i++ {
		bit := n >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j |= bit
		if i < j {
			values[i], values[j] = values[j], values[i]
		}
	}

	sign := -1.0
	if inverse {
		sign = 1
	}
	for length := 2; length <= n; length *= 2 {
		step := cmplx.Rect(1, sign*2*math.Pi/float64(length))
		for start := 0; start < n; start += length {
			twiddle := complex(1, 0)
			for k := range length / 2 {
				even := values[start+k]
				odd := values[start+k+length/2] * twiddle
				values[start+k] = even + odd
				values[start+k+length/2] = even - odd
				twiddle *= step
			}
		}
	}
}
