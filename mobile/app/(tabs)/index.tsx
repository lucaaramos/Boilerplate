import { useRouter } from "expo-router";
import React from "react";
import { Text, View } from "react-native";
import { useAuth } from "@/core/auth/useAuth";
import { useSubscription } from "@/core/billing/useSubscription";
import { Button, Card, ScreenContainer } from "@/core/ui";

export default function HomeScreen() {
  const router = useRouter();
  const { user } = useAuth();
  const { isPro } = useSubscription();

  return (
    <ScreenContainer scrollable className="gap-5">
      <View className="flex-row items-center justify-between">
        <View>
          <Text className="text-2xl font-bold text-slate-900">Inicio</Text>
          <Text className="mt-0.5 text-sm text-slate-500">
            {user?.email ?? ""}
          </Text>
        </View>

        <View
          className={`rounded-full px-3 py-1 ${
            isPro ? "bg-indigo-100" : "bg-slate-200"
          }`}
        >
          <Text
            className={`text-xs font-bold uppercase ${
              isPro ? "text-indigo-700" : "text-slate-700"
            }`}
          >
            {isPro ? "PRO" : "FREE"}
          </Text>
        </View>
      </View>

      <Card className="gap-2">
        <Text className="text-lg font-semibold text-slate-900">
          Módulo de Nicho
        </Text>
        <Text className="text-sm leading-5 text-slate-600">
          Esta pantalla es el punto de entrada principal de tu aplicación.
          Agrega los módulos y pantallas específicos de tu dominio dentro de{" "}
          <Text className="font-semibold text-slate-800">
            src/features/&lt;domain_name&gt;/
          </Text>{" "}
          sin modificar la capa reutilizable de{" "}
          <Text className="font-semibold text-slate-800">src/core/</Text>.
        </Text>
      </Card>

      {!isPro ? (
        <Card className="gap-3 border-indigo-200 bg-indigo-50">
          <Text className="text-base font-semibold text-indigo-950">
            Desbloquea funciones Pro
          </Text>
          <Text className="text-sm text-indigo-800">
            Actualiza tu plan para acceder a todas las funcionalidades premium
            de la app.
          </Text>
          <Button
            title="Ver planes Pro"
            onPress={() => router.push("/paywall")}
          />
        </Card>
      ) : null}
    </ScreenContainer>
  );
}
