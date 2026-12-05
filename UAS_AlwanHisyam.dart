import 'dart:io';

// ===========================================================
// Kalkulator Sederhana - Dart (Pemrograman Berorientasi Objek)
// Konsep OOP: class, object, constructor, inheritance,
// abstract class, polymorphism, encapsulation (private), getter
// ===========================================================

/// Exception khusus untuk pembagian dengan nol.
class PembagianNolException implements Exception {
  final String pesan;
  PembagianNolException([this.pesan = 'Tidak bisa membagi dengan nol']);

  @override
  String toString() => pesan;
}

/// Abstract class: kerangka dasar untuk semua operasi.
abstract class Operasi {
  final String nama;
  final String simbol;

  Operasi(this.nama, this.simbol);

  // Method yang HARUS di-override oleh class turunan.
  double hitung(double a, double b);
}

/// Inheritance: class turunan dari Operasi.
class Penjumlahan extends Operasi {
  Penjumlahan() : super('Penjumlahan', '+');

  @override
  double hitung(double a, double b) => a + b;
}

class Pengurangan extends Operasi {
  Pengurangan() : super('Pengurangan', '-');

  @override
  double hitung(double a, double b) => a - b;
}

class Perkalian extends Operasi {
  Perkalian() : super('Perkalian', '*');

  @override
  double hitung(double a, double b) => a * b;
}

class Pembagian extends Operasi {
  Pembagian() : super('Pembagian', '/');

  @override
  double hitung(double a, double b) {
    if (b == 0) throw PembagianNolException();
    return a / b;
  }
}

/// Class utama kalkulator.
class Kalkulator {
  // Encapsulation: properti private (diawali underscore).
  final Map<String, Operasi> _daftarOperasi = {};
  final List<String> _riwayat = [];

  // Constructor: mendaftarkan semua operasi yang tersedia.
  Kalkulator() {
    final semuaOperasi = <Operasi>[
      Penjumlahan(),
      Pengurangan(),
      Perkalian(),
      Pembagian(),
    ];
    for (final op in semuaOperasi) {
      _daftarOperasi[op.simbol] = op;
    }
  }

  // Getter: akses baca saja dari luar class.
  List<Operasi> get daftarOperasi => _daftarOperasi.values.toList();
  List<String> get riwayat => List.unmodifiable(_riwayat);

  /// Menghitung a [simbol] b, lalu menyimpannya ke riwayat.
  double hitung(double a, String simbol, double b) {
    final operasi = _daftarOperasi[simbol];
    if (operasi == null) {
      throw ArgumentError('Operator "$simbol" tidak dikenal');
    }

    // Polymorphism: method hitung() berperilaku sesuai jenis operasinya.
    final hasil = operasi.hitung(a, b);
    _riwayat.add('${_format(a)} $simbol ${_format(b)} = ${_format(hasil)}');
    return hasil;
  }

  void hapusRiwayat() => _riwayat.clear();

  /// Tampilkan 5 sebagai "5", bukan "5.0".
  static String _format(double angka) {
    return angka == angka.truncateToDouble()
        ? angka.toInt().toString()
        : angka.toString();
  }

  static String format(double angka) => _format(angka);
}

// ===========================================================
// Program utama (antarmuka console)
// ===========================================================

double? _bacaAngka(String label) {
  stdout.write(label);
  final input = stdin.readLineSync()?.trim().replaceAll(',', '.');
  return double.tryParse(input ?? '');
}

void _tampilkanMenu(Kalkulator kalkulator) {
  print('\n===== KALKULATOR SEDERHANA =====');
  for (final op in kalkulator.daftarOperasi) {
    print('  ${op.simbol}  : ${op.nama}');
  }
  print('  h  : Lihat riwayat');
  print('  c  : Hapus riwayat');
  print('  q  : Keluar');
  print('================================');
}

void _tampilkanIdentitas() {
  print('================================');
  print('Nama  : MUH. ALWAN HISYAM. H');
  print('NIM   : D0426002');
  print('Kelas : SISTEM INFORMASI 26 A');
  print('================================');
}

void main() {
  _tampilkanIdentitas();
  final kalkulator = Kalkulator();

  while (true) {
    _tampilkanMenu(kalkulator);
    stdout.write('Pilih operator: ');
    final pilihan = stdin.readLineSync()?.trim().toLowerCase() ?? '';

    if (pilihan == 'q') {
      print('Terima kasih, sampai jumpa!');
      break;
    }

    if (pilihan == 'h') {
      if (kalkulator.riwayat.isEmpty) {
        print('Riwayat masih kosong.');
      } else {
        print('\n--- Riwayat ---');
        for (var i = 0; i < kalkulator.riwayat.length; i++) {
          print('${i + 1}. ${kalkulator.riwayat[i]}');
        }
      }
      continue;
    }

    if (pilihan == 'c') {
      kalkulator.hapusRiwayat();
      print('Riwayat dihapus.');
      continue;
    }

    final angka1 = _bacaAngka('Masukkan angka pertama: ');
    final angka2 = _bacaAngka('Masukkan angka kedua  : ');

    if (angka1 == null || angka2 == null) {
      print('Input tidak valid! Masukkan angka yang benar.');
      continue;
    }

    try {
      final hasil = kalkulator.hitung(angka1, pilihan, angka2);
      print('Hasil: ${Kalkulator.format(angka1)} $pilihan '
          '${Kalkulator.format(angka2)} = ${Kalkulator.format(hasil)}');
    } on PembagianNolException catch (e) {
      print('Error: $e');
    } on ArgumentError catch (e) {
      print('Error: ${e.message}');
    }
  }
}
