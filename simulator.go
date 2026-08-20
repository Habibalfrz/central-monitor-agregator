package main

import (
	"fmt"
	"math"
	"math/rand"
	"net"
	"strings"
	"time"
)

func main() {
	// 1. Konek ke Backend Go lu
	conn, err := net.Dial("tcp", "127.0.0.1:9000")
	if err != nil {
		fmt.Println("Gagal konek ke Backend! Pastikan backend lu nyala di port 9000.")
		return
	}
	defer conn.Close()

	fmt.Println("🚀 Simulator Mindray Berhasil Konek ke 127.0.0.1:9000")
	fmt.Printf("IP Asal (Bed ID) simulator ini adalah: %s\n", conn.LocalAddr().String())
	fmt.Println("Mengirim data stream HL7...")

	tick := 0.0

	for {
		// 2. Bikin Data Numerik Palsu
		hr := 75 + rand.Intn(10)
		spo2 := 96 + rand.Intn(4)
		sys := 115 + rand.Intn(10)
		dia := 75 + rand.Intn(8)

		// 3. Bikin Data Gelombang (Sine Wave)
		var ecgData []string
		var plethData []string
		for i := 0; i < 30; i++ { // 30 sample per detik
			ecgVal := math.Sin(tick)*50 + 50   // Gelombang ECG (dummy)
			plethVal := math.Cos(tick)*40 + 50 // Gelombang PLETH (dummy)

			// Format nilai float ke 2 desimal
			ecgData = append(ecgData, fmt.Sprintf("%.2f", ecgVal))
			plethData = append(plethData, fmt.Sprintf("%.2f", plethVal))

			tick += 0.2 // Kecepatan gelombang
		}

		// Mindray biasanya menggunakan karakter '^' atau spasi untuk memisahkan array data gelombang
		ecgWaveStr := strings.Join(ecgData, "^")
		plethWaveStr := strings.Join(plethData, "^")

		// 4. Rakit Pesan HL7 murni
		// MSH = Message Header, PID = Patient Info, OBX = Observation Result
		// Standar pembatas segmen HL7 adalah Carriage Return (\r)

		hl7Msg := "MSH|^~\\&|MINDRAY|ICU|AGGREGATOR|SERVER|20260820000000||ORU^R01|10001|P|2.3.1\r" +
			"PID|1||RM-12345||PASIEN^DUMMY||19900101|M\r" +
			fmt.Sprintf("OBX|1|NM|147842^MDC_ECG_HEART_RATE^MDC||%d|bpm|||||F\r", hr) +
			fmt.Sprintf("OBX|2|NM|150456^MDC_PULS_OXIM_SAT_O2^MDC||%d|%%|||||F\r", spo2) +
			fmt.Sprintf("OBX|3|NM|150017^MDC_PRESS_BLD_NONINV_SYS^MDC||%d|mmHg|||||F\r", sys) +
			fmt.Sprintf("OBX|4|NM|150018^MDC_PRESS_BLD_NONINV_DIA^MDC||%d|mmHg|||||F\r", dia) +
			fmt.Sprintf("OBX|5|NA|131328^MDC_ECG_ELEC_POTL_I^MDC||%s||||||F\r", ecgWaveStr) +
			fmt.Sprintf("OBX|6|NA|150452^MDC_PULS_OXIM_PLETH^MDC||%s||||||F\r", plethWaveStr)

		// 5. Bungkus dengan protokol MLLP (Karakter sakral medis: \x0b di awal, \x1c\x0d di akhir)
		mllpPayload := "\x0b" + hl7Msg + "\x1c\x0d"

		// 6. Kirim ke TCP Backend
		_, err = conn.Write([]byte(mllpPayload))
		if err != nil {
			fmt.Println("Koneksi terputus:", err)
			break
		}

		fmt.Printf("Sent -> HR: %d | SpO2: %d | SYS/DIA: %d/%d\n", hr, spo2, sys, dia)

		// Kirim setiap 1 detik
		time.Sleep(1 * time.Second)
	}
}
