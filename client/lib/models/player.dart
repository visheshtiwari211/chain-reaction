class Player {
  final int id;
  final String name;
  final String color;
  final bool alive;

  const Player({
    required this.id,
    required this.name,
    required this.color,
    this.alive = true,
  });

  factory Player.fromJson(Map<String, dynamic> json) {
    return Player(
      id: json['id'] as int,
      name: json['name'] as String,
      color: json['color'] as String? ?? '',
      alive: json['alive'] as bool? ?? true,
    );
  }
}
