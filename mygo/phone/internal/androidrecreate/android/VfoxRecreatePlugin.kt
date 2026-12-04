// Copyright 2026 Han Li and contributors
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package dev.mygo

import android.app.Activity
import android.app.Application
import android.content.Intent
import android.os.Bundle
import org.json.JSONObject

/**
 * Keeps the app as it was when Android makes its Activity again (the Go package around this file says why).
 *
 * mygo makes the plugins as it starts Go, while the first Activity is being made: before that Activity opens its Intent,
 * and before it resumes. A later Activity of the process reaches the callbacks, which run from its super.onCreate, before
 * it opens its Intent too.
 */
class VfoxRecreatePlugin : MyGoPlugin {
    init {
        // The Activity that starts the process, where Android makes it again after it ended the app.
        if (HostImpl.restoring) HostImpl.activity?.let(::forgetLink)
        (HostImpl.app as Application).registerActivityLifecycleCallbacks(object : Application.ActivityLifecycleCallbacks {
            override fun onActivityCreated(activity: Activity, savedInstanceState: Bundle?) {
                if (savedInstanceState != null) forgetLink(activity)
            }

            // mygo gives each Activity a back callback that takes nothing until it reads what the window in front takes,
            // which in onCreate is none, and Go tells the host only when what it takes changes. The window of an Activity
            // is added once it has resumed: what is posted to its views runs after that.
            override fun onActivityResumed(activity: Activity) {
                activity.window.decorView.post { HostImpl.updateBack() }
            }

            override fun onActivityStarted(activity: Activity) {}
            override fun onActivityPaused(activity: Activity) {}
            override fun onActivityStopped(activity: Activity) {}
            override fun onActivitySaveInstanceState(activity: Activity, outState: Bundle) {}
            override fun onActivityDestroyed(activity: Activity) {}
        })
    }

    /**
     * Takes the link out of the Intent of an Activity that Android makes again: the Activity before it opened it, and
     * Android keeps the Intent. A link that comes while the app runs reaches it by onNewIntent, which this leaves alone.
     */
    private fun forgetLink(activity: Activity) {
        val intent = activity.intent ?: return
        if (intent.action == Intent.ACTION_VIEW && intent.data != null) activity.intent = Intent(intent).setData(null)
    }

    override fun call(method: String, args: JSONObject, reply: PluginReply) {
        reply.failure(PluginFailure("NoMethod", method))
    }
}
