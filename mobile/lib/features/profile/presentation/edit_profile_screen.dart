import 'package:flutter/material.dart';
import 'package:flutter_riverpod/flutter_riverpod.dart';
import 'package:go_router/go_router.dart';
import 'package:intl/intl.dart';
import '../../../core/network/providers.dart';

class EditProfileScreen extends ConsumerStatefulWidget {
  const EditProfileScreen({super.key});

  @override
  ConsumerState<EditProfileScreen> createState() => _EditProfileScreenState();
}

class _EditProfileScreenState extends ConsumerState<EditProfileScreen> {
  final _firstNameController = TextEditingController();
  final _lastNameController = TextEditingController();
  final _emailController = TextEditingController();
  DateTime? _birthday;
  String? _phone;
  bool _isLoading = false;
  bool _isSaving = false;
  String? _error;

  // Original values to detect changes
  String? _origFirstName;
  String? _origLastName;
  String? _origEmail;
  DateTime? _origBirthday;

  @override
  void initState() {
    super.initState();
    _loadProfile();
  }

  Future<void> _loadProfile() async {
    setState(() => _isLoading = true);
    try {
      final api = ref.read(apiClientProvider);
      final data = await api.getMe('');
      if (data is Map<String, dynamic>) {
        _firstNameController.text = data['first_name'] ?? '';
        _lastNameController.text = data['last_name'] ?? '';
        _emailController.text = data['email'] ?? '';
        _phone = data['phone'] ?? '';
        if (data['birthday'] != null) {
          _birthday = DateTime.tryParse(data['birthday']);
        }
        _origFirstName = _firstNameController.text;
        _origLastName = _lastNameController.text;
        _origEmail = _emailController.text;
        _origBirthday = _birthday;
      }
    } catch (e) {
      _error = 'Error al cargar perfil';
    } finally {
      if (mounted) setState(() => _isLoading = false);
    }
  }

  bool get _hasChanges {
    return _firstNameController.text != _origFirstName ||
        _lastNameController.text != _origLastName ||
        _emailController.text != _origEmail ||
        _birthday != _origBirthday;
  }

  String? _validateFirstName(String? value) {
    if (value == null || value.trim().isEmpty) return 'El nombre es obligatorio';
    if (value.trim().length > 100) return 'Máximo 100 caracteres';
    return null;
  }

  String? _validateLastName(String? value) {
    if (value == null || value.trim().isEmpty) return 'El apellido es obligatorio';
    if (value.trim().length > 100) return 'Máximo 100 caracteres';
    return null;
  }

  String? _validateEmail(String? value) {
    if (value == null || value.trim().isEmpty) return null; // optional
    final emailRegex = RegExp(r'^[\w\.\+\-]+@[\w\-]+\.[a-zA-Z]{2,}$');
    if (!emailRegex.hasMatch(value.trim())) return 'Email no válido';
    return null;
  }

  String? _validateBirthday() {
    if (_birthday == null) return null;
    final now = DateTime.now();
    int age = now.year - _birthday!.year;
    if (now.month < _birthday!.month ||
        (now.month == _birthday!.month && now.day < _birthday!.day)) {
      age--;
    }
    if (age < 18) return 'Edad mínima: 18 años';
    if (age > 100) return 'Edad máxima: 100 años';
    return null;
  }

  Future<void> _pickBirthday() async {
    final now = DateTime.now();
    final picked = await showDatePicker(
      context: context,
      initialDate: _birthday ?? DateTime(now.year - 25),
      firstDate: DateTime(now.year - 100),
      lastDate: DateTime(now.year - 18),
      helpText: 'Seleccioná tu fecha de nacimiento',
      cancelText: 'Cancelar',
      confirmText: 'Aceptar',
    );
    if (picked != null) {
      setState(() => _birthday = picked);
    }
  }

  Future<void> _save() async {
    // Client-side validation
    final fnErr = _validateFirstName(_firstNameController.text);
    final lnErr = _validateLastName(_lastNameController.text);
    final emErr = _validateEmail(_emailController.text);
    final bdErr = _validateBirthday();

    if (fnErr != null || lnErr != null || emErr != null || bdErr != null) {
      ScaffoldMessenger.of(context).showSnackBar(
        SnackBar(content: Text(fnErr ?? lnErr ?? emErr ?? bdErr!), backgroundColor: Colors.redAccent),
      );
      return;
    }

    setState(() => _isSaving = true);

    final body = <String, dynamic>{};
    if (_firstNameController.text != _origFirstName) {
      body['first_name'] = _firstNameController.text.trim();
    }
    if (_lastNameController.text != _origLastName) {
      body['last_name'] = _lastNameController.text.trim();
    }
    if (_emailController.text != _origEmail) {
      body['email'] = _emailController.text.trim();
    }
    if (_birthday != _origBirthday && _birthday != null) {
      body['birthday'] = DateFormat('yyyy-MM-dd').format(_birthday!);
    }

    try {
      final api = ref.read(apiClientProvider);
      await api.updateProfile('', body);
      if (mounted) {
        ScaffoldMessenger.of(context).showSnackBar(
          const SnackBar(
            content: Text('Perfil actualizado'),
            backgroundColor: Color(0xFF2E7D32),
          ),
        );
        ref.invalidate(customerProvider);
        context.pop(true); // true = changed
      }
    } catch (e) {
      if (mounted) {
        String msg = 'Error al guardar';
        if (e.toString().contains('401')) {
          context.go('/auth/phone');
          return;
        }
        // Try to extract error message
        final errStr = e.toString();
        if (errStr.contains('VALIDATION_ERROR')) {
          msg = errStr.contains('message')
              ? errStr.split('message')[1]
              : 'Error de validación';
        } else if (errStr.contains('SocketException') || errStr.contains('Connection')) {
          msg = 'Sin conexión, intentalo de nuevo';
        }
        ScaffoldMessenger.of(context).showSnackBar(
          SnackBar(content: Text(msg), backgroundColor: Colors.redAccent),
        );
      }
    } finally {
      if (mounted) setState(() => _isSaving = false);
    }
  }

  @override
  Widget build(BuildContext context) {
    final brandColor = const Color(0xFFE8A838);
    final bdayError = _validateBirthday();

    return Scaffold(
      backgroundColor: const Color(0xFF0A0A0A),
      appBar: AppBar(
        title: const Text('Editar perfil'),
        backgroundColor: Colors.transparent,
      ),
      body: _isLoading
          ? const Center(child: CircularProgressIndicator())
          : _error != null
              ? Center(child: Text(_error!, style: const TextStyle(color: Colors.redAccent)))
              : ListView(
                  padding: const EdgeInsets.all(16),
                  children: [
                    _buildTextField(
                      controller: _firstNameController,
                      label: 'Nombre',
                      validator: _validateFirstName,
                    ),
                    const SizedBox(height: 16),
                    _buildTextField(
                      controller: _lastNameController,
                      label: 'Apellido',
                      validator: _validateLastName,
                    ),
                    const SizedBox(height: 16),
                    _buildTextField(
                      controller: _emailController,
                      label: 'Email',
                      keyboardType: TextInputType.emailAddress,
                      validator: _validateEmail,
                    ),
                    const SizedBox(height: 16),

                    // Birthday
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const Text('Cumpleaños', style: TextStyle(color: Colors.grey, fontSize: 14)),
                        const SizedBox(height: 8),
                        InkWell(
                          onTap: _pickBirthday,
                          borderRadius: BorderRadius.circular(8),
                          child: Container(
                            padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                            decoration: BoxDecoration(
                              border: Border.all(
                                color: bdayError != null ? Colors.redAccent : const Color(0xFF333333),
                              ),
                              borderRadius: BorderRadius.circular(8),
                              color: const Color(0xFF1A1A1A),
                            ),
                            child: Row(
                              children: [
                                Expanded(
                                  child: Text(
                                    _birthday != null
                                        ? DateFormat('dd/MM/yyyy').format(_birthday!)
                                        : 'No definido',
                                    style: TextStyle(
                                      color: _birthday != null ? Colors.white : Colors.grey,
                                    ),
                                  ),
                                ),
                                const Icon(Icons.calendar_today, color: Colors.grey, size: 20),
                              ],
                            ),
                          ),
                        ),
                        if (bdayError != null)
                          Padding(
                            padding: const EdgeInsets.only(top: 4, left: 4),
                            child: Text(bdayError, style: const TextStyle(color: Colors.redAccent, fontSize: 12)),
                          ),
                      ],
                    ),
                    const SizedBox(height: 16),

                    // Phone (disabled)
                    Column(
                      crossAxisAlignment: CrossAxisAlignment.start,
                      children: [
                        const Text('Teléfono', style: TextStyle(color: Colors.grey, fontSize: 14)),
                        const SizedBox(height: 8),
                        Container(
                          padding: const EdgeInsets.symmetric(horizontal: 12, vertical: 14),
                          decoration: BoxDecoration(
                            border: Border.all(color: const Color(0xFF333333)),
                            borderRadius: BorderRadius.circular(8),
                            color: const Color(0xFF111111),
                          ),
                          child: Row(
                            children: [
                              Expanded(
                                child: Text(
                                  _phone ?? '',
                                  style: const TextStyle(color: Colors.grey),
                                ),
                              ),
                              const Icon(Icons.lock_outline, color: Colors.grey, size: 18),
                            ],
                          ),
                        ),
                        const Padding(
                          padding: EdgeInsets.only(top: 4, left: 4),
                          child: Text(
                            'El teléfono no se puede modificar',
                            style: TextStyle(color: Colors.grey, fontSize: 11),
                          ),
                        ),
                      ],
                    ),
                    const SizedBox(height: 32),

                    // Save button
                    SizedBox(
                      width: double.infinity,
                      height: 48,
                      child: ElevatedButton(
                        onPressed: _hasChanges && !_isSaving ? _save : null,
                        style: ElevatedButton.styleFrom(
                          backgroundColor: brandColor,
                          foregroundColor: Colors.black,
                          disabledBackgroundColor: brandColor.withValues(alpha: 0.3),
                          shape: RoundedRectangleBorder(borderRadius: BorderRadius.circular(8)),
                        ),
                        child: _isSaving
                            ? const SizedBox(
                                height: 20,
                                width: 20,
                                child: CircularProgressIndicator(strokeWidth: 2, color: Colors.black),
                              )
                            : const Text('Guardar cambios', style: TextStyle(fontWeight: FontWeight.bold)),
                      ),
                    ),
                  ],
                ),
    );
  }

  Widget _buildTextField({
    required TextEditingController controller,
    required String label,
    String? Function(String?)? validator,
    TextInputType? keyboardType,
  }) {
    return Column(
      crossAxisAlignment: CrossAxisAlignment.start,
      children: [
        Text(label, style: const TextStyle(color: Colors.grey, fontSize: 14)),
        const SizedBox(height: 8),
        TextFormField(
          controller: controller,
          keyboardType: keyboardType,
          style: const TextStyle(color: Colors.white),
          onChanged: (_) => setState(() {}), // to update _hasChanges
          decoration: InputDecoration(
            filled: true,
            fillColor: const Color(0xFF1A1A1A),
            enabledBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(8),
              borderSide: const BorderSide(color: Color(0xFF333333)),
            ),
            focusedBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(8),
              borderSide: const BorderSide(color: Color(0xFFE8A838)),
            ),
            errorBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(8),
              borderSide: const BorderSide(color: Colors.redAccent),
            ),
            focusedErrorBorder: OutlineInputBorder(
              borderRadius: BorderRadius.circular(8),
              borderSide: const BorderSide(color: Colors.redAccent),
            ),
            errorText: validator?.call(controller.text),
          ),
        ),
      ],
    );
  }

  @override
  void dispose() {
    _firstNameController.dispose();
    _lastNameController.dispose();
    _emailController.dispose();
    super.dispose();
  }
}
