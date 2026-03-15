class Cell {
  final int orbs;
  final int ownerID;

  const Cell({this.orbs = 0, this.ownerID = -1});

  factory Cell.fromJson(Map<String, dynamic> json) {
    return Cell(
      orbs: json['orbs'] as int? ?? 0,
      ownerID: json['owner_id'] as int? ?? -1,
    );
  }
}
