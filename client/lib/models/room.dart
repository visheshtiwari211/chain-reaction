class RoomPlayer {
  final String clientID;
  final String name;
  final int playerID;
  final bool isAI;

  const RoomPlayer({
    required this.clientID,
    required this.name,
    required this.playerID,
    this.isAI = false,
  });

  factory RoomPlayer.fromJson(Map<String, dynamic> json) {
    return RoomPlayer(
      clientID: json['client_id'] as String? ?? '',
      name: json['name'] as String,
      playerID: json['player_id'] as int,
      isAI: json['is_ai'] as bool? ?? false,
    );
  }
}

class RoomState {
  final String code;
  final String hostID;
  final List<RoomPlayer> players;
  final String phase;

  const RoomState({
    required this.code,
    required this.hostID,
    required this.players,
    required this.phase,
  });

  factory RoomState.fromJson(Map<String, dynamic> json) {
    return RoomState(
      code: json['code'] as String? ?? '',
      hostID: json['host_id'] as String? ?? '',
      players: (json['players'] as List?)
              ?.map((p) => RoomPlayer.fromJson(p as Map<String, dynamic>))
              .toList() ??
          [],
      phase: json['phase'] as String? ?? 'waiting',
    );
  }
}
