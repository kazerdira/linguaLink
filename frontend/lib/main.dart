import 'package:flutter/material.dart';
import 'package:flutter/services.dart';
import 'package:flutter_bloc/flutter_bloc.dart';
import 'package:permission_handler/permission_handler.dart';
import 'package:provider/provider.dart';
import 'core/network/api_client.dart';
import 'core/theme/app_theme.dart';
import 'data/local/database/app_database.dart';
import 'data/repositories/auth_repository.dart';
import 'data/repositories/chat_repository.dart';
import 'data/repositories/user_repository.dart';
import 'data/repositories/connection_repository.dart';
import 'data/repositories/group_repository.dart';
import 'data/services/websocket_service.dart';
import 'data/services/presence_service.dart';
import 'data/services/notification_service.dart';
import 'data/services/sync_service.dart';
import 'domain/repositories/i_auth_repository.dart';
import 'domain/repositories/i_chat_repository.dart';
import 'domain/repositories/i_user_repository.dart';
import 'domain/repositories/i_connection_repository.dart';
import 'domain/repositories/i_group_repository.dart';
import 'presentation/bloc/auth/bloc.dart';
import 'presentation/bloc/chat/bloc.dart';
import 'presentation/bloc/connection/bloc.dart';
import 'presentation/bloc/group/bloc.dart';
import 'presentation/bloc/user/bloc.dart';
import 'presentation/screens/splash_screen.dart';

/// Global navigator key for navigation from anywhere
final GlobalKey<NavigatorState> navigatorKey = GlobalKey<NavigatorState>();

/// Stream controller for navigation events
class NavigationService {
  static final NavigationService _instance = NavigationService._internal();
  factory NavigationService() => _instance;
  NavigationService._internal();

  /// Callback to navigate to connection requests (pending tab)
  VoidCallback? onNavigateToConnectionRequests;
}

void main() async {
  WidgetsFlutterBinding.ensureInitialized();

  // Initialize local database (Hive)
  await AppDatabase.initialize();
  print('✅ Local database initialized');

  // Initialize notification service with tap handler
  await NotificationService().initialize(
    onTap: (payload, type) {
      print('🔔 Notification tap: type=$type, payload=$payload');
      if (type == 'connection_request') {
        // Navigate to pending connection requests
        NavigationService().onNavigateToConnectionRequests?.call();
      }
    },
  );

  // Request notification permission (Android 13+)
  await _requestNotificationPermission();

  // Set system UI style
  SystemChrome.setSystemUIOverlayStyle(const SystemUiOverlayStyle(
    statusBarColor: Colors.transparent,
    statusBarIconBrightness: Brightness.light,
    systemNavigationBarColor: AppColors.darkBackground,
    systemNavigationBarIconBrightness: Brightness.light,
  ));

  // Lock to portrait mode
  SystemChrome.setPreferredOrientations([
    DeviceOrientation.portraitUp,
    DeviceOrientation.portraitDown,
  ]);

  runApp(const LinguaLinkApp());
}

Future<void> _requestNotificationPermission() async {
  final status = await Permission.notification.status;
  if (status.isDenied) {
    await Permission.notification.request();
  }
}

class LinguaLinkApp extends StatelessWidget {
  const LinguaLinkApp({super.key});

  @override
  Widget build(BuildContext context) {
    return MultiRepositoryProvider(
      providers: [
        RepositoryProvider<ApiClient>(
          create: (context) => ApiClient(),
        ),
        RepositoryProvider<WebSocketService>(
          create: (context) => WebSocketService(
            apiClient: context.read<ApiClient>(),
          ),
        ),
        RepositoryProvider<SyncService>(
          create: (context) {
            final syncService = SyncService();
            syncService.initialize();
            return syncService;
          },
          lazy: false, // Initialize immediately
        ),
        RepositoryProvider<IAuthRepository>(
          create: (context) => AuthRepository(
            apiClient: context.read<ApiClient>(),
          ),
        ),
        RepositoryProvider<IUserRepository>(
          create: (context) => UserRepository(
            apiClient: context.read<ApiClient>(),
          ),
        ),
        RepositoryProvider<IConnectionRepository>(
          create: (context) => ConnectionRepository(
            apiClient: context.read<ApiClient>(),
            webSocketService: context.read<WebSocketService>(),
          ),
        ),
        RepositoryProvider<IGroupRepository>(
          create: (context) => GroupRepository(
            apiClient: context.read<ApiClient>(),
          ),
        ),
        RepositoryProvider<IChatRepository>(
          create: (context) => ChatRepository(
            apiClient: context.read<ApiClient>(),
            webSocketService: context.read<WebSocketService>(),
          ),
        ),
      ],
      child: ChangeNotifierProvider<PresenceService>(
        create: (context) => PresenceService(
          webSocketService: context.read<WebSocketService>(),
        ),
        child: MultiBlocProvider(
          providers: [
            BlocProvider<AuthBloc>(
              create: (context) => AuthBloc(
                authRepository: context.read<IAuthRepository>(),
                syncService: context.read<SyncService>(),
              ),
            ),
            BlocProvider<ChatBloc>(
              create: (context) => ChatBloc(
                chatRepository: context.read<IChatRepository>(),
              ),
            ),
            BlocProvider<ConnectionBloc>(
              create: (context) => ConnectionBloc(
                repository: context.read<IConnectionRepository>()
                    as ConnectionRepository,
              ),
            ),
            BlocProvider<GroupBloc>(
              create: (context) => GroupBloc(
                repository: context.read<IGroupRepository>() as GroupRepository,
              ),
            ),
            BlocProvider<UserBloc>(
              create: (context) => UserBloc(
                repository: context.read<IUserRepository>() as UserRepository,
              ),
            ),
          ],
          child: MaterialApp(
            title: 'LinguaLink',
            debugShowCheckedModeBanner: false,
            theme: AppTheme.light,
            darkTheme: AppTheme.dark,
            themeMode: ThemeMode.dark, // Default to dark theme for premium look
            home: const SplashScreen(),
          ),
        ),
      ),
    );
  }
}
