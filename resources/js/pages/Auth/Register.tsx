import { Form, Head, Link } from '@inertiajs/react';

export default function Register() {
    return (
        <div className="mx-auto flex min-h-screen max-w-md items-center px-6 py-10 text-[#1b1b18]">
            <Head title="Register" />
            <div className="w-full">
                <h1 className="text-2xl font-medium">Create an account</h1>
                <Form method="post" action="/register" className="mt-6 space-y-4">
                    {({ errors, processing }) => (
                        <>
                            <div>
                                <label className="mb-1 block text-sm">Name</label>
                                <input name="name" className="w-full rounded border border-[#d9d9d6] px-3 py-2" />
                                {errors.name && <p className="mt-1 text-sm text-red-600">{errors.name}</p>}
                            </div>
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
                            <div>
                                <label className="mb-1 block text-sm">Confirm password</label>
                                <input
                                    name="password_confirmation"
                                    type="password"
                                    className="w-full rounded border border-[#d9d9d6] px-3 py-2"
                                />
                            </div>
                            <button
                                disabled={processing}
                                className="w-full rounded bg-[#1b1b18] px-4 py-2 text-sm font-medium text-white disabled:opacity-60"
                            >
                                Create account
                            </button>
                        </>
                    )}
                </Form>
                <p className="mt-4 text-sm text-[#706f6c]">
                    Already have an account?{' '}
                    <Link href="/login" className="underline underline-offset-4">
                        Log in
                    </Link>
                </p>
            </div>
        </div>
    );
}
