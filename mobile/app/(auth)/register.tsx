import { Link } from "expo-router";
import React, { useState } from "react";
import { Text, View } from "react-native";
import { extractApiErrorMessage } from "@/core/api/types";
import { useAuth } from "@/core/auth/useAuth";
import { Button, Card, Input, ScreenContainer } from "@/core/ui";

export default function RegisterScreen() {
  const { register } = useAuth();
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirmPassword, setConfirmPassword] = useState("");
  const [errorMessage, setErrorMessage] = useState<string | null>(null);
  const [submitting, setSubmitting] = useState(false);

  const handleSubmit = async () => {
    setErrorMessage(null);
    if (!email.trim() || !password) {
      setErrorMessage("Completa todos los campos requeridos.");
      return;
    }
    if (password.length < 8) {
      setErrorMessage("La contraseña debe tener al menos 8 caracteres.");
      return;
    }
    if (password !== confirmPassword) {
      setErrorMessage("Las contraseñas no coinciden.");
      return;
    }

    setSubmitting(true);
    try {
      await register(email, password);
    } catch (err) {
      setErrorMessage(extractApiErrorMessage(err));
    } finally {
      setSubmitting(false);
    }
  };

  return (
    <ScreenContainer scrollable keyboardAvoiding className="justify-center">
      <View className="mb-8">
        <Text className="text-3xl font-bold text-slate-900">Crear cuenta</Text>
        <Text className="mt-2 text-base text-slate-600">
          Regístrate para comenzar a usar la aplicación.
        </Text>
      </View>

      <Card className="gap-4">
        {errorMessage ? (
          <View className="rounded-xl border border-rose-200 bg-rose-50 p-3">
            <Text className="text-sm text-rose-700">{errorMessage}</Text>
          </View>
        ) : null}

        <Input
          label="Correo electrónico"
          value={email}
          onChangeText={setEmail}
          placeholder="tu@email.com"
          autoCapitalize="none"
          autoCorrect={false}
          keyboardType="email-address"
          textContentType="emailAddress"
        />

        <Input
          label="Contraseña"
          value={password}
          onChangeText={setPassword}
          placeholder="Mínimo 8 caracteres"
          secureTextEntry
          textContentType="newPassword"
        />

        <Input
          label="Confirmar contraseña"
          value={confirmPassword}
          onChangeText={setConfirmPassword}
          placeholder="Repite tu contraseña"
          secureTextEntry
          textContentType="newPassword"
        />

        <Button
          title="Crear cuenta"
          onPress={handleSubmit}
          loading={submitting}
          className="mt-2"
        />
      </Card>

      <View className="mt-6 flex-row items-center justify-center gap-1">
        <Text className="text-sm text-slate-600">¿Ya tienes cuenta?</Text>
        <Link href="/(auth)/login" asChild>
          <Text className="text-sm font-semibold text-indigo-600">
            Inicia sesión
          </Text>
        </Link>
      </View>
    </ScreenContainer>
  );
}
