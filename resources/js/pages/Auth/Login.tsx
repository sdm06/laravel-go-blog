import { Form, Head, Link } from '@inertiajs/react';

export default function Login() {
    return (
        <div className="mx-auto flex min-h-screen max-w-md items-center px-6 py-10 text-[#1b1b18]">
            <Head title="Log in" />
            <div className="w-full">
                <h1 className="text-2xl font-medium">Log in</h1>
                <p className="mt-2 text-sm text-[#706f6c]">Use your account to publish posts.</p>
                <Form method="post" action="/login" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="mb-1 block text-sm">Email</label>
                                <input
                                    name="email"
                                    type="email"
                                    className="w-full rounded border border-[#d9d9d6] px-3 py-2"
                                />
                                {errors.email && <p className="mt-1 text-sm text-red-600">{errors.email}</p>}
                            </div>
                            <div>
                                <label className="mb-1 block text-sm">Password</label>
                                <input
                                    name="password"
                                    type="password"
                                    className="w-full rounded border border-[#d9d9d6] px-3 py-2"
                                />
                                {errors.password && <p className="mt-1 text-sm text-red-600">{errors.password}</p>}
                            </div>
                            <label className="flex items-center gap-2 text-sm text-[#706f6c]">
                                <input type="checkbox" name="remember" value="1" /> Remember me
                            </label>
                            <button
                                disabled={processing}
                                className="w-full rounded bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white disabled:opacity-60"
                            >
                                Log in
                            </button>
                        </>
                    )}
                </Form>
                <p className="mt-4 text-sm text-[#706f6c]">
                    No account?{' '}
                    <Link href="/register" className="underline underline-offset-4">
                        Register
                    </Link>
                </p>
            </div>
        </div>
    );
}
